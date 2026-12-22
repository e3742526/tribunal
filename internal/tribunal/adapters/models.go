package adapters

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
	"sync"

	"github.com/e3742526/tribunal/internal/acpwire"
	"github.com/e3742526/tribunal/internal/sharedcatalog"
)

// ModelCatalogEntry describes the models one configured adapter exposes.
// Live provider discovery is preferred; the vendored fleet roster (or the
// operator's own configuration) remains visible with an explicit warning when
// discovery is unavailable, so an unreachable CLI never looks like an adapter
// with no models.
type ModelCatalogEntry struct {
	Adapter string   `json:"adapter"`
	Source  string   `json:"source"`
	Default string   `json:"default,omitempty"`
	Models  []string `json:"models,omitempty"`
	Error   string   `json:"error,omitempty"`
}

// ModelDiscovery is one adapter's live answer: where it came from, which
// model the provider currently defaults to, and what it advertises.
type ModelDiscovery struct {
	Source  string
	Default string
	Models  []string
}

// ModelDiscoverer is implemented by adapters that may be able to enumerate
// their own models.
type ModelDiscoverer interface {
	DiscoverModels(ctx context.Context, workdir string) (ModelDiscovery, error)
}

// ErrNoModelListSurface reports that a provider has no model-list command at
// all, which is a fact about the CLI rather than a failure to reach it. The
// catalog keeps the roster fallback silently in that case; every other error
// stays visible so an unreachable or unauthenticated provider is never
// mistaken for one that simply has no list command.
var ErrNoModelListSurface = errors.New("provider exposes no model-list surface")

// DiscoverModels inspects every registered adapter. Providers with a native
// model-list surface are queried concurrently so one slow or wedged provider
// does not serially delay the whole catalog. Defaults supplies the model an
// adapter is configured to use when the provider does not report one.
func (r *Registry) DiscoverModels(ctx context.Context, workdir string, defaults map[string]string) []ModelCatalogEntry {
	ids := make([]string, 0, len(r.adapters))
	for id := range r.adapters {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	entries := make([]ModelCatalogEntry, len(ids))
	var wg sync.WaitGroup
	for index, id := range ids {
		entries[index] = fallbackModelCatalog(id, defaults[id])
		discoverer, ok := r.adapters[id].(ModelDiscoverer)
		if !ok {
			continue
		}
		wg.Add(1)
		go func(index int, discoverer ModelDiscoverer) {
			defer wg.Done()
			live, err := discoverer.DiscoverModels(ctx, workdir)
			if err != nil {
				if !errors.Is(err, ErrNoModelListSurface) {
					entries[index].Error = err.Error()
				}
				return
			}
			entries[index].Source = live.Source
			if strings.TrimSpace(live.Default) != "" {
				entries[index].Default = strings.TrimSpace(live.Default)
			}
			entries[index].Models = sharedcatalog.UniqueModels(live.Models, entries[index].Default)
		}(index, discoverer)
	}
	wg.Wait()
	return entries
}

// fallbackModelCatalog reports what is known without contacting a provider:
// the vendored fleet roster where it carries entries for the adapter, and
// otherwise only whatever the operator configured.
func fallbackModelCatalog(adapter, configuredDefault string) ModelCatalogEntry {
	models := sharedcatalog.MaintainedModelsFor(adapter)
	source := "maintained"
	if len(models) == 0 {
		source = "config"
	}
	return ModelCatalogEntry{
		Adapter: adapter,
		Source:  source,
		Default: strings.TrimSpace(configuredDefault),
		Models:  sharedcatalog.UniqueModels(models, configuredDefault),
	}
}

// DiscoverModels asks a vendor CLI for its own model list. Only the adapters
// whose CLI exposes one answer; the rest report that plainly so the caller
// keeps the roster fallback instead of showing an empty provider.
func (a *Subprocess) DiscoverModels(ctx context.Context, workdir string) (ModelDiscovery, error) {
	switch a.AdapterID {
	case "agy":
		out, err := a.runModelList(ctx, workdir, "models")
		if err != nil {
			return ModelDiscovery{}, err
		}
		models := sharedcatalog.ParseAgyModelList(out)
		if len(models) == 0 {
			return ModelDiscovery{}, fmt.Errorf("agy models returned no parseable model IDs")
		}
		return ModelDiscovery{Source: "cli", Models: models}, nil
	case "grok":
		out, err := a.runModelList(ctx, workdir, "models")
		if err != nil {
			return ModelDiscovery{}, err
		}
		models, defaultModel := sharedcatalog.ParseGrokModelList(out)
		if len(models) == 0 {
			return ModelDiscovery{}, fmt.Errorf("grok models returned no parseable model IDs")
		}
		return ModelDiscovery{Source: "cli", Default: defaultModel, Models: models}, nil
	default:
		return ModelDiscovery{}, fmt.Errorf("%s: %w", a.AdapterID, ErrNoModelListSurface)
	}
}

// Before the first review the state directory may not exist. Only probes
// that actually launch a CLI need a private working directory. Never run
// a provider in the document directory as a fallback.
func discoveryDir(workdir string) (string, func(), error) {
	if _, err := os.Stat(workdir); workdir == "" || !os.IsNotExist(err) {
		return workdir, func() {}, nil
	}
	dir, err := os.MkdirTemp("", "tribunal-models-*")
	if err != nil {
		return "", nil, fmt.Errorf("create model discovery directory: %w", err)
	}
	return dir, func() { _ = os.RemoveAll(dir) }, nil
}

func (a *Subprocess) runModelList(ctx context.Context, workdir string, args ...string) ([]byte, error) {
	binary, err := exec.LookPath(a.Binary)
	if err != nil {
		return nil, fmt.Errorf("%s model discovery is unavailable: %w", a.AdapterID, err)
	}
	workdir, cleanup, err := discoveryDir(workdir)
	if err != nil {
		return nil, err
	}
	defer cleanup()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Dir = workdir
	cmd.Env = restrictedEnv()
	configureProcess(cmd)
	output := newBoundedBuffer(256 << 10)
	cmd.Stdout, cmd.Stderr = output, output
	if err := cmd.Run(); err != nil {
		return nil, modelListError(a.AdapterID, output.Bytes(), err)
	}
	return output.Bytes(), nil
}

func modelListError(adapter string, output []byte, err error) error {
	detail := strings.TrimSpace(string(output))
	if len(detail) > 512 {
		detail = detail[:512] + "..."
	}
	if detail == "" {
		return fmt.Errorf("%s model discovery failed: %w", adapter, err)
	}
	return fmt.Errorf("%s model discovery failed: %w: %s", adapter, err, detail)
}

// lockedBuffer is a bytes.Buffer safe for one writer goroutine and a
// concurrent reader. boundedBuffer is not: it is only ever read after the
// process it captured has been waited on.
type lockedBuffer struct {
	mu     sync.Mutex
	buffer bytes.Buffer
}

func (b *lockedBuffer) Write(data []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Write(data)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.String()
}

// DiscoverModels reads the model choices Vibe advertises on a fresh ACP
// session. It reuses the same handshake an invocation performs and prompts
// for nothing, so discovery stays a read-only probe.
func (a *MistralAcp) DiscoverModels(ctx context.Context, workdir string) (ModelDiscovery, error) {
	binary, err := exec.LookPath(a.binary())
	if err != nil {
		return ModelDiscovery{}, fmt.Errorf("%s model discovery is unavailable: %w", a.ID(), err)
	}
	workdir, cleanup, err := discoveryDir(workdir)
	if err != nil {
		return ModelDiscovery{}, err
	}
	defer cleanup()
	procCtx, stopProc := context.WithCancel(ctx)
	defer stopProc()

	cmd := exec.CommandContext(procCtx, binary, a.ExtraArgs...)
	cmd.Dir = workdir
	cmd.Env = restrictedEnv()
	configureProcess(cmd)
	// os/exec's copy goroutine and this function both touch the buffer, so it
	// must be safe for a concurrent read even though the read below is
	// ordered after the child is reaped.
	stderr := &lockedBuffer{}
	cmd.Stderr = stderr

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return ModelDiscovery{}, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return ModelDiscovery{}, err
	}
	if err := cmd.Start(); err != nil {
		return ModelDiscovery{}, fmt.Errorf("%s model discovery could not start: %w", a.ID(), err)
	}

	rpc := acpwire.New(stdin)
	serveDone := make(chan error, 1)
	go func() { serveDone <- rpc.Serve(stdout) }()
	var reapOnce sync.Once
	reap := func() {
		reapOnce.Do(func() {
			stopProc()
			_ = stdin.Close()
			<-serveDone
			_ = cmd.Wait()
		})
	}
	defer reap()

	session, err := a.newACPSession(procCtx, rpc, workdir)
	if err != nil {
		return ModelDiscovery{}, fmt.Errorf("%s model discovery %w", a.ID(), err)
	}
	defaultModel, models := acpwire.ModelConfig(session.ConfigOptions)
	if len(models) == 0 {
		// Reap the agent before reading its diagnostic: nothing orders the
		// child's stderr write against the session/new reply just consumed,
		// so reading while os/exec's copy goroutine is still draining the
		// pipe can drop the very explanation this error exists to surface.
		// cmd.Wait blocks until that copy has finished.
		reap()
		if detail := strings.TrimSpace(stderr.String()); detail != "" {
			return ModelDiscovery{}, fmt.Errorf("%s session advertised no model options: %s", a.ID(), detail)
		}
		return ModelDiscovery{}, fmt.Errorf("%s session advertised no model options", a.ID())
	}
	return ModelDiscovery{Source: "acp", Default: defaultModel, Models: models}, nil
}
