package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/yourusername/shazam/internal/api"
	"github.com/yourusername/shazam/internal/database"
	"github.com/yourusername/shazam/internal/fingerprint"
	"github.com/yourusername/shazam/internal/indexer"
	"github.com/yourusername/shazam/internal/matcher"
	"github.com/yourusername/shazam/pkg/utils"
)

var (
	// Global flags
	verbose bool

	// Index command flags
	musicDir   string
	outputPath string

	// Serve command flags
	indexPath string
	port      int
)

var rootCmd = &cobra.Command{
	Use:   "shazam",
	Short: "Shazam Clone - Audio Recognition System",
	Long:  `A command-line audio recognition system that identifies songs from audio fragments.`,
}

var indexCmd = &cobra.Command{
	Use:   "index",
	Short: "Index a music library",
	Long:  `Process a directory of audio files and build a searchable fingerprint index.`,
	Run:   runIndex,
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the API server",
	Long:  `Start an HTTP server that provides an API endpoint for audio identification.`,
	Run:   runServe,
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose logging")

	// Get default music directory from environment variable or use default
	defaultMusicDir := os.Getenv("SHAZAM_MUSIC_DIR")
	if defaultMusicDir == "" {
		defaultMusicDir = "./example_music"
	}

	// Index command flags
	indexCmd.Flags().StringVarP(&musicDir, "dir", "d", defaultMusicDir, "Directory containing music files")
	indexCmd.Flags().StringVarP(&outputPath, "output", "o", "./index.db", "Output path for the index database")

	// Serve command flags
	serveCmd.Flags().StringVarP(&indexPath, "index", "i", "./index.db", "Path to the index database")
	serveCmd.Flags().IntVarP(&port, "port", "p", 8080, "HTTP server port")

	// Add commands
	rootCmd.AddCommand(indexCmd)
	rootCmd.AddCommand(serveCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func runIndex(cmd *cobra.Command, args []string) {
	if verbose {
		utils.SetLogLevel("debug")
	}

	utils.Log.Infof("Shazam Indexer - Building music library index")
	utils.Log.Infof("Music directory: %s", musicDir)
	utils.Log.Infof("Output database: %s", outputPath)

	// Create indexer configuration
	config := indexer.IndexerConfig{
		MusicDir:       musicDir,
		OutputPath:     outputPath,
		SpectrogramCfg: fingerprint.DefaultSpectrogramConfig(),
		PeakCfg:        fingerprint.DefaultPeakConfig(),
		FingerprintCfg: fingerprint.DefaultFingerprintConfig(),
	}

	// Create and run indexer
	idx := indexer.NewIndexer(config)

	err := idx.IndexDirectory()
	if err != nil {
		utils.Log.Fatalf("Indexing failed: %v", err)
	}

	// Print statistics
	db := idx.GetDatabase()
	stats := db.Stats()

	utils.Log.Infof("✅ Indexing complete!")
	utils.Log.Infof("   Songs indexed: %d", stats["song_count"])
	utils.Log.Infof("   Unique hashes: %d", stats["unique_hashes"])
	utils.Log.Infof("   Database saved to: %s", outputPath)

	fileInfo, err := os.Stat(outputPath)
	if err == nil {
		utils.Log.Infof("   Database size: %s", utils.FormatFileSize(fileInfo.Size()))
	}
}

func runServe(cmd *cobra.Command, args []string) {
	if verbose {
		utils.SetLogLevel("debug")
	}

	utils.Log.Infof("Shazam API Server - Starting")
	utils.Log.Infof("Index database: %s", indexPath)
	utils.Log.Infof("Server port: %d", port)

	// Load database
	utils.Log.Info("Loading index database...")
	db, err := database.LoadFromFile(indexPath)
	if err != nil {
		utils.Log.Fatalf("Failed to load database: %v", err)
	}

	stats := db.Stats()
	utils.Log.Infof("✅ Database loaded successfully")
	utils.Log.Infof("   Songs: %d", stats["song_count"])
	utils.Log.Infof("   Unique hashes: %d", stats["unique_hashes"])

	// Create matcher
	m := matcher.NewMatcher(db)

	// Create API handler
	handler := api.NewAPIHandler(m)

	// Create router
	router := api.NewRouter(handler)

	// Start server with timeouts
	addr := fmt.Sprintf(":%d", port)

	server := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  60 * time.Second,  // Time to read request (upload)
		WriteTimeout: 120 * time.Second, // Time to write response
		IdleTimeout:  240 * time.Second, // Time to keep connection alive
	}

	utils.Log.Infof("🚀 Server listening on http://localhost%s", addr)
	utils.Log.Infof("   POST http://localhost%s/api/v1/identify", addr)
	utils.Log.Infof("   GET  http://localhost%s/api/v1/health", addr)
	utils.Log.Infof("   Timeouts: Read=60s, Write=120s, Idle=240s")

	err = server.ListenAndServe()
	if err != nil {
		utils.Log.Fatalf("Server failed: %v", err)
	}
}
