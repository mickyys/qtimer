package main

import (
	"agent/internal/apppaths"
	"agent/internal/config"
	"agent/internal/ipc"
	"agent/internal/logger"
	"agent/internal/processor"
	"agent/internal/racecheck"
	"agent/internal/sender"
	"agent/internal/state"
	"agent/internal/utils"
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"time"

	"github.com/kardianos/service"
)

type program struct {
	exit            chan struct{}
	cfg             *config.Config
	appState        *state.State
	configPath      string
	logPath         string
	statePath       string
	installIDPath   string
	installationID  string
	processingFiles map[string]bool
	processingMutex sync.Mutex
	wg              sync.WaitGroup
	ipcServer       *ipc.Server
}

func (p *program) Start(s service.Service) error {
	p.exit = make(chan struct{})
	p.processingFiles = make(map[string]bool)
	go p.run()
	return nil
}

func (p *program) run() {
	// Initialize logger
	logger.InitLogger(p.logPath)
	logger.Info.Println("Agent service starting...")

	// Load configuration
	var err error
	p.cfg, err = config.LoadConfig(p.configPath)
	if err != nil {
		logger.Error.Fatalf("Failed to load configuration: %v", err)
	}

	// Create the watched and output directories automatically at startup
	dirs := []string{p.cfg.DirectoryToWatch, p.cfg.CompletedDirectory, p.cfg.ErrorDirectory}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			logger.Error.Fatalf("Failed to create directory %s: %v", dir, err)
		}
	}

	// Load state
	p.appState, err = state.LoadState(p.statePath)
	if err != nil {
		logger.Error.Fatalf("Failed to load state: %v", err)
	}

	// Re-queue any files that were in 'Processing' state during the last shutdown
	requeuedCount := p.appState.RequeueProcessingFiles()
	if requeuedCount > 0 {
		logger.Info.Printf("Re-queued %d files that were in a 'Processing' state.", requeuedCount)
		if err := p.appState.SaveState(p.statePath); err != nil {
			logger.Error.Printf("Failed to save state after re-queuing files: %v", err)
		}
	}

	p.startIPCServer()

	id, err := apppaths.LoadOrCreateInstallID(p.installIDPath)
	if err != nil {
		logger.Error.Printf("Failed to load installation id: %v", err)
	} else {
		p.installationID = id
	}

	ticker := time.NewTicker(time.Duration(p.cfg.CheckIntervalSeconds) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// La configuración puede haber cambiado desde la UI (Task 05):
			// se re-lee en cada ciclo para que los cambios apliquen sin
			// reiniciar el servicio. Solo el intervalo de revisión y el
			// timeout efectivo se actualizan con el siguiente arranque.
			p.reloadConfig()
			p.scanAndProcessFiles()
		case <-p.exit:
			ticker.Stop()
			// Wait for any running jobs to finish
			p.wg.Wait()
			return
		}
	}
}

// reloadConfig re-lee el archivo de configuración compartido. Si falla o no
// cambió, conserva la configuración anterior para no interrumpir el ciclo.
func (p *program) reloadConfig() {
	cfg, err := config.LoadConfig(p.configPath)
	if err != nil {
		logger.Error.Printf("Failed to reload config, keeping previous: %v", err)
		return
	}
	if reflect.DeepEqual(p.cfg, cfg) {
		return
	}
	p.cfg = cfg
	logger.Info.Println("Configuration reloaded from disk (saved by the Desktop app)")
}

func (p *program) Stop(s service.Service) error {
	logger.Info.Println("Agent service stopping...")
	if p.ipcServer != nil {
		p.ipcServer.Stop()
	}
	if p.appState != nil {
		if err := p.appState.SaveState(p.statePath); err != nil {
			logger.Error.Printf("Failed to save state on shutdown: %v", err)
		}
	}
	close(p.exit)
	logger.Close()
	return nil
}

// startIPCServer exposes the local Named Pipe used by the Desktop application.
// It is read-only by design: the Desktop never mutates the agent through the
// pipe; service control (start/stop/restart/status) goes through the Windows
// SCM, and config updates are applied by the service itself (Task 05).
func (p *program) startIPCServer() {
	p.ipcServer = ipc.NewServer(ipc.Handler{
		Config: func() (any, error) {
			if p.cfg == nil {
				return nil, fmt.Errorf("config not loaded")
			}
			return p.cfg, nil
		},
		Status: func() (any, error) {
			return p.ipcStatus(), nil
		},
		Files: func() (any, error) {
			if p.appState == nil {
				return nil, fmt.Errorf("state not loaded")
			}
			return p.appState.GetFileStatesCopy(), nil
		},
		Logs: func(lines int) (any, error) {
			return utils.TailLog(p.logPath, lines)
		},
	})
	if err := p.ipcServer.Start(); err != nil {
		logger.Error.Printf("Failed to start IPC server: %v", err)
		return
	}
	logger.Info.Println("IPC server (Named Pipe) started")
}

// ipcStatus builds a compact snapshot of the service state for the Desktop.
type ipcStatus struct {
	Running         bool     `json:"running"`
	Pending         int      `json:"pending"`
	Processing      int      `json:"processing"`
	Failed          int      `json:"failed"`
	Completed       int      `json:"completed"`
	ProcessingFiles []string `json:"processing_files"`
	LastSync        string   `json:"last_sync"`
}

func (p *program) ipcStatus() ipcStatus {
	st := ipcStatus{
		Running: true,
		Pending: 0,
	}
	if p.appState != nil {
		st.Pending = len(p.appState.GetFilesByStatus(state.StatusPending))
		st.Processing = len(p.appState.GetFilesByStatus(state.StatusProcessing))
		st.Failed = len(p.appState.GetFilesByStatus(state.StatusFailed))
		st.Completed = len(p.appState.GetFilesByStatus(state.StatusCompleted))
		last := p.appState.GetLastSync()
		if !last.IsZero() {
			st.LastSync = last.Format(time.RFC3339)
		}
	}
	p.processingMutex.Lock()
	st.ProcessingFiles = make([]string, 0, len(p.processingFiles))
	for f := range p.processingFiles {
		st.ProcessingFiles = append(st.ProcessingFiles, f)
	}
	p.processingMutex.Unlock()
	return st
}

func main() {
	ex, err := os.Executable()
	if err != nil {
		log.Fatalf("Failed to get executable path: %v", err)
	}
	exPath := filepath.Dir(ex)

	// El Service y el Desktop comparten una única configuración en una
	// ubicación estándar (Task 05). Si el usuario ya tenía el layout legacy
	// junto al ejecutable, se migra automáticamente sin perder datos.
	if err := apppaths.MigrateLegacy(exPath); err != nil {
		log.Printf("Warning: failed to migrate legacy files: %v", err)
	}

	prg := &program{
		configPath:    apppaths.ConfigPath(exPath),
		logPath:       apppaths.LogPath(exPath),
		statePath:     apppaths.StatePath(exPath),
		installIDPath: apppaths.InstallIDFilePath(exPath),
	}

	svcConfig := &service.Config{
		Name:        "GoAgent",
		DisplayName: "Go File Agent",
		Description: "Monitors a directory and sends modified files.",
	}

	s, err := service.New(prg, svcConfig)
	if err != nil {
		log.Fatal(err)
	}

	if len(os.Args) > 1 {
		var err error
		switch os.Args[1] {
		case "setup":
			// Instala (no-op si ya existe) y arranca en un único proceso.
			// Lo usa el Desktop elevado (prompt UAC) para el botón
			// "Instalar", de modo que solo aparezca un aviso de permisos.
			if ctrlErr := service.Control(s, "install"); ctrlErr != nil {
				log.Printf("setup: install skipped: %v", ctrlErr)
			}
			err = service.Control(s, "start")
		default:
			err = service.Control(s, os.Args[1])
		}
		if err != nil {
			log.Fatal(err)
		}
		return
	}

	err = s.Run()
	if err != nil {
		log.Fatal(err)
	}
}

func (p *program) scanAndProcessFiles() {
	logger.Info.Println("Scanning for new or modified files...")

	// First, update file states based on directory scan
	err := processor.UpdateFileStates(p.cfg.DirectoryToWatch, p.appState)
	if err != nil {
		logger.Error.Printf("Error scanning directory: %v", err)
		return
	}

	filesToProcess := p.appState.GetFilesByStatus(state.StatusPending)
	if len(filesToProcess) == 0 {
		logger.Info.Println("No pending files to process.")
		return
	}

	logger.Info.Printf("Found %d pending files. Processing...", len(filesToProcess))

	// Process each file asynchronously
	for filePath := range filesToProcess {
		p.processingMutex.Lock()
		// Avoid processing the same file multiple times concurrently
		if p.processingFiles[filePath] {
			p.processingMutex.Unlock()
			continue
		}
		p.processingFiles[filePath] = true
		p.processingMutex.Unlock()

		p.wg.Add(1)
		go p.processFileWrapper(filePath)
	}

	// Wait for all spawned goroutines to complete
	p.wg.Wait()
	logger.Info.Println("Processing cycle finished.")

	// Record when this scan/processing cycle finished so the UI can show it.
	p.appState.SetLastSync()

	// Save the state after a full processing cycle
	if err := p.appState.SaveState(p.statePath); err != nil {
		logger.Error.Printf("Failed to save state after processing cycle: %v", err)
	}
}

func (p *program) processFileWrapper(filePath string) {
	defer func() {
		p.wg.Done()
		p.processingMutex.Lock()
		delete(p.processingFiles, filePath)
		p.processingMutex.Unlock()
	}()

	// Update status to Processing
	p.appState.UpdateFileStatus(filePath, state.StatusProcessing, nil)
	logger.Info.Printf("Processing %s", filePath)

	var err error
	for i := 0; i < p.cfg.MaxRetries; i++ {
		err = p.processFile(filePath)
		if err == nil {
			break // Success
		}
		logger.Error.Printf("Attempt %d/%d failed for %s: %v", i+1, p.cfg.MaxRetries, filePath, err)
		p.appState.IncrementRetryCount(filePath)

		// Wait before retrying
		time.Sleep(time.Duration(p.cfg.RetryDelaySeconds) * time.Second)
	}

	if err != nil {
		logger.Error.Printf("All retries failed for %s. Moving to error directory.", filePath)
		p.appState.UpdateFileStatus(filePath, state.StatusFailed, err)
		p.appState.SetProcessedAt(filePath)
		errDir := p.cfg.ErrorDirectory
		if moveErr := utils.MoveFile(filePath, errDir, true); moveErr != nil {
			logger.Error.Printf("Failed to move file %s to error directory: %v", filePath, moveErr)
		}
		return
	}

	logger.Info.Printf("Successfully processed %s. Moving to completed directory.", filePath)
	p.appState.UpdateFileStatus(filePath, state.StatusCompleted, nil)
	p.appState.SetProcessedAt(filePath)
	completedDir := p.cfg.CompletedDirectory
	if moveErr := utils.MoveFile(filePath, completedDir, true); moveErr != nil {
		logger.Error.Printf("Failed to move file %s to completed directory: %v", filePath, moveErr)
	}
}

// processFile contains the core logic for processing a single file.
func (p *program) processFile(filePath string) error {
	if p.cfg.IncrementalUpload {
		return p.processFileIncremental(filePath)
	}

	logger.Info.Printf("Starting upload for file: %s", filePath)

	// Get the file's hash from the state
	fileState, ok := p.appState.GetFileState(filePath)
	if !ok {
		return fmt.Errorf("could not find state for file %s", filePath)
	}
	hash := fileState.Hash

	// Create a context with a timeout for the operation
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(p.cfg.HTTPTimeoutSeconds)*time.Second)
	defer cancel()

	// Upload the file and its hash
	err := sender.SendFile(ctx, filePath, p.cfg.UploadEndpoint, hash, time.Duration(p.cfg.HTTPTimeoutSeconds)*time.Second, p.installationID)
	if err != nil {
		return fmt.Errorf("upload failed: %w", err)
	}

	logger.Info.Printf("Successfully uploaded file: %s", filePath)
	return nil
}

// incrementalBatchSize limita las filas por petición para no enviar cuerpos enormes.
const incrementalBatchSize = 500

// processFileIncremental sube solo las filas nuevas o modificadas del archivo
// (identidad CHIP+DORSAL). Las filas se marcan como enviadas únicamente cuando
// el servidor responde 200, de modo que un reintento solo reenvía lo pendiente.
func (p *program) processFileIncremental(filePath string) error {
	fileName := filepath.Base(filePath)
	logger.Info.Printf("Starting incremental upload for file: %s", filePath)

	raw, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("read file: %w", err)
	}
	parsed, err := racecheck.Parse(raw)
	if err != nil {
		return fmt.Errorf("parse file: %w", err)
	}

	sent := p.appState.GetSentRows(fileName)

	// Una clave repetida dentro del archivo conserva la última fila.
	type pendingRow struct {
		key  string
		hash string
		row  racecheck.Row
	}
	index := make(map[string]int)
	var pending []pendingRow
	skipped := 0
	for _, row := range parsed.Rows {
		key, ok := row.Key()
		if !ok {
			skipped++
			continue
		}
		item := pendingRow{key: key, hash: row.Hash(), row: row}
		if i, seen := index[key]; seen {
			pending[i] = item
			continue
		}
		index[key] = len(pending)
		pending = append(pending, item)
	}
	if skipped > 0 {
		logger.Error.Printf("%s: %d rows skipped because CHIP or DORSAL is missing", fileName, skipped)
	}

	toSend := pending[:0:0]
	for _, item := range pending {
		if sent[item.key] != item.hash {
			toSend = append(toSend, item)
		}
	}
	if len(toSend) == 0 {
		logger.Info.Printf("%s: no new or modified rows to upload", fileName)
		return nil
	}

	timeout := time.Duration(p.cfg.HTTPTimeoutSeconds) * time.Second
	endpoint := p.cfg.IncrementalEndpoint()
	for start := 0; start < len(toSend); start += incrementalBatchSize {
		end := start + incrementalBatchSize
		if end > len(toSend) {
			end = len(toSend)
		}
		batch := toSend[start:end]

		payload := sender.IncrementalPayload{
			FileName:  fileName,
			EventName: parsed.EventName,
			Rows:      make([]map[string]string, len(batch)),
		}
		confirmed := make(map[string]string, len(batch))
		for i, item := range batch {
			payload.Rows[i] = item.row
			confirmed[item.key] = item.hash
		}

		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		result, err := sender.SendIncremental(ctx, endpoint, payload, timeout, p.installationID)
		cancel()
		if err != nil {
			return fmt.Errorf("incremental upload failed: %w", err)
		}

		p.appState.MarkRowsSent(fileName, confirmed)
		if err := p.appState.SaveState(p.statePath); err != nil {
			logger.Error.Printf("Failed to save state after batch: %v", err)
		}
		logger.Info.Printf("%s: batch uploaded (%d new, %d updated, %d unchanged)", fileName, result.Inserted, result.Updated, result.Unchanged)
	}

	logger.Info.Printf("Successfully uploaded %d rows from %s", len(toSend), fileName)
	return nil
}
