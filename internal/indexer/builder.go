package indexer

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/yourusername/shazam/internal/audio"
	"github.com/yourusername/shazam/internal/database"
	"github.com/yourusername/shazam/internal/fingerprint"
	"github.com/yourusername/shazam/pkg/utils"
)

// MaxAudioDurationForIndex is the maximum duration to process per song
// 45 seconds is enough to create a unique fingerprint signature while using less memory
const MaxAudioDurationForIndex = 45.0 // seconds

// IndexerConfig holds configuration for the indexer
type IndexerConfig struct {
	MusicDir       string
	OutputPath     string
	SpectrogramCfg fingerprint.SpectrogramConfig
	PeakCfg        fingerprint.PeakConfig
	FingerprintCfg fingerprint.FingerprintConfig
	NumWorkers     int  // Number of parallel workers (0 = auto)
	SaveInterval   int  // Save database every N songs (0 = only at end)
}

// Indexer indexes a music library
type Indexer struct {
	config IndexerConfig
	db     *database.Database
	mu     sync.Mutex // Protects database writes
}

// IndexResult holds the result of indexing a single file
type IndexResult struct {
	FilePath     string
	SongInfo     *database.SongInfo
	Fingerprints []fingerprint.Fingerprint
	Error        error
}

// NewIndexer creates a new indexer
func NewIndexer(config IndexerConfig) *Indexer {
	// Auto-detect number of workers if not specified
	if config.NumWorkers <= 0 {
		config.NumWorkers = runtime.NumCPU() - 1
		if config.NumWorkers < 1 {
			config.NumWorkers = 1
		}
	}

	// Default save interval
	if config.SaveInterval <= 0 {
		config.SaveInterval = 50 // Save every 50 songs
	}

	return &Indexer{
		config: config,
		db:     database.NewDatabase(),
	}
}

// IndexDirectory processes all audio files in a directory recursively
func (idx *Indexer) IndexDirectory() error {
	startTime := time.Now()
	utils.Log.Infof("Indexing directory: %s", idx.config.MusicDir)
	utils.Log.Infof("Using %d parallel workers (use -w to adjust)", idx.config.NumWorkers)
	utils.Log.Infof("Processing first %.0f seconds of each song", MaxAudioDurationForIndex)
	utils.Log.Infof("Estimated memory usage: ~%d MB per worker", 150)

	if !utils.FileExists(idx.config.MusicDir) {
		return fmt.Errorf("music directory not found: %s", idx.config.MusicDir)
	}

	var audioFiles []string

	// Walk directory to find audio files
	err := filepath.Walk(idx.config.MusicDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && utils.IsAudioFile(path) {
			audioFiles = append(audioFiles, path)
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("failed to walk directory: %v", err)
	}

	totalFiles := len(audioFiles)
	utils.Log.Infof("Found %d audio files to index", totalFiles)

	if totalFiles == 0 {
		return nil
	}

	// Create channels for work distribution
	jobs := make(chan string, idx.config.NumWorkers*2)
	results := make(chan IndexResult, idx.config.NumWorkers*2)

	// Start workers
	var wg sync.WaitGroup
	for w := 0; w < idx.config.NumWorkers; w++ {
		wg.Add(1)
		go idx.worker(w, jobs, results, &wg)
	}

	// Start result collector in a goroutine
	var indexed int32
	var failed int32
	done := make(chan bool)

	go func() {
		lastSave := 0
		gcCounter := 0
		for result := range results {
			if result.Error != nil {
				atomic.AddInt32(&failed, 1)
				utils.Log.Warnf("Failed: %s - %v", filepath.Base(result.FilePath), result.Error)
			} else {
				// Add to database (thread-safe)
				idx.mu.Lock()
				err := idx.db.AddSong(result.SongInfo, result.Fingerprints)
				idx.mu.Unlock()

				// Clear fingerprints from result to help GC
				result.Fingerprints = nil

				if err != nil {
					atomic.AddInt32(&failed, 1)
					utils.Log.Warnf("DB error for %s: %v", filepath.Base(result.FilePath), err)
				} else {
					current := int(atomic.AddInt32(&indexed, 1))

					// Progress logging every 10 files or percentage milestones
					if current%10 == 0 || current == totalFiles {
						elapsed := time.Since(startTime)
						rate := float64(current) / elapsed.Seconds()
						remaining := time.Duration(float64(totalFiles-current)/rate) * time.Second
						utils.Log.Infof("Progress: %d/%d (%.1f%%) - %.1f songs/sec - ETA: %v",
							current, totalFiles, float64(current)/float64(totalFiles)*100, rate, remaining.Round(time.Second))
					}

					// Incremental save
					if idx.config.SaveInterval > 0 && current-lastSave >= idx.config.SaveInterval {
						idx.mu.Lock()
						if idx.config.OutputPath != "" {
							utils.Log.Infof("Saving checkpoint at %d songs...", current)
							idx.db.SaveToFile(idx.config.OutputPath)
						}
						idx.mu.Unlock()
						lastSave = current
					}
				}
			}

			// Periodic GC to prevent memory buildup
			gcCounter++
			if gcCounter%20 == 0 {
				runtime.GC()
			}
		}
		done <- true
	}()

	// Send jobs to workers
	for _, filePath := range audioFiles {
		jobs <- filePath
	}
	close(jobs)

	// Wait for all workers to finish
	wg.Wait()
	close(results)

	// Wait for result collector to finish
	<-done

	finalIndexed := int(atomic.LoadInt32(&indexed))
	finalFailed := int(atomic.LoadInt32(&failed))
	elapsed := time.Since(startTime)

	utils.Log.Infof("Indexing complete in %v", elapsed.Round(time.Second))
	utils.Log.Infof("Successfully indexed: %d/%d files", finalIndexed, totalFiles)
	if finalFailed > 0 {
		utils.Log.Warnf("Failed: %d files", finalFailed)
	}
	utils.Log.Infof("Average speed: %.2f songs/second", float64(finalIndexed)/elapsed.Seconds())

	// Final save
	if idx.config.OutputPath != "" {
		utils.Log.Infof("Saving final database to %s...", idx.config.OutputPath)
		err = idx.db.SaveToFile(idx.config.OutputPath)
		if err != nil {
			return fmt.Errorf("failed to save database: %v", err)
		}
	}

	return nil
}

// worker processes files from the jobs channel
func (idx *Indexer) worker(id int, jobs <-chan string, results chan<- IndexResult, wg *sync.WaitGroup) {
	defer wg.Done()

	for filePath := range jobs {
		result := idx.processFile(filePath)
		results <- result
	}
}

// processFile processes a single file and returns the result
func (idx *Indexer) processFile(filePath string) IndexResult {
	result := IndexResult{FilePath: filePath}

	// Extract metadata first (lightweight operation)
	metadata, err := audio.ExtractMetadata(filePath)
	if err != nil {
		result.Error = fmt.Errorf("metadata extraction failed: %v", err)
		return result
	}

	// Decode audio
	audioData, err := audio.DecodeAudio(filePath)
	if err != nil {
		result.Error = fmt.Errorf("audio decoding failed: %v", err)
		return result
	}

	// Store original duration before trimming
	originalDuration := audioData.Duration

	// Limit audio duration to save processing time and memory
	if audioData.Duration > MaxAudioDurationForIndex {
		endSample := int(MaxAudioDurationForIndex * float64(audioData.SampleRate))
		if endSample > len(audioData.Samples) {
			endSample = len(audioData.Samples)
		}
		// Create new smaller slice to allow GC of original large buffer
		trimmedSamples := make([]float64, endSample)
		copy(trimmedSamples, audioData.Samples[:endSample])
		audioData.Samples = trimmedSamples
		audioData.Duration = float64(endSample) / float64(audioData.SampleRate)
	}

	// Extract fingerprints
	fingerprints, err := fingerprint.ExtractFromAudioWithConfig(
		audioData,
		idx.config.SpectrogramCfg,
		idx.config.PeakCfg,
		idx.config.FingerprintCfg,
	)

	// Free audio data immediately after fingerprinting
	audioData = nil

	if err != nil {
		result.Error = fmt.Errorf("fingerprint extraction failed: %v", err)
		return result
	}

	// Create song info with original duration
	result.SongInfo = &database.SongInfo{
		ID:       utils.GenerateSongID(filePath),
		Title:    metadata.Title,
		Artist:   metadata.Artist,
		FilePath: filePath,
		Duration: originalDuration,
	}
	result.Fingerprints = fingerprints

	return result
}

// IndexFile processes a single audio file (for backwards compatibility)
func (idx *Indexer) IndexFile(filePath string) error {
	result := idx.processFile(filePath)
	if result.Error != nil {
		return result.Error
	}

	return idx.db.AddSong(result.SongInfo, result.Fingerprints)
}

// GetDatabase returns the indexer's database
func (idx *Indexer) GetDatabase() *database.Database {
	return idx.db
}
