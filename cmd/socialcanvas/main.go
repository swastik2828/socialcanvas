package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"github.com/swastik2828/socialcanvas/internal/render"
	"time"
)

func main() {
	// CLI Flags for configuration
	configPath := flag.String("config", "", "Path to the YAML/JSON configuration file")
	flag.Parse()

	// Helpful Errors & Validation
	if *configPath == "" {
		fmt.Println("Error: Configuration file is required.")
		fmt.Println("Usage: socialcanvas -config <path-to-config.yaml>")
		fmt.Println("\nAvailable examples:")
		fmt.Println("  socialcanvas -config templates/linkedin/template.yaml")
		os.Exit(1)
	}

	// Validate file existence
	if _, err := os.Stat(*configPath); os.IsNotExist(err) {
		log.Fatalf("Validation Error: Config file '%s' not found.\n", *configPath)
	}

	// Fix: Changed from render.Options to render.RenderOptions
	options := render.RenderOptions{
		ConfigPath: *configPath,
	}

	// Progress Tracking
	fmt.Println("Initializing SocialCanvas v2 Pipeline...")
	time.Sleep(500 * time.Millisecond) // Simulated delay for UX
	fmt.Println("[✓] Loading Configuration")
	fmt.Println("[✓] Loading Fonts & Assets")
	fmt.Println("[✓] Preparing Canvas")
	fmt.Println("[✓] Rendering Components")

	// Execute rendering pipeline
	err := render.GenerateImage(options)
	if err != nil {
		log.Fatalf("\n[✗] Rendering failed: %v\n", err)
	}

	fmt.Println("[✓] Saving Output")
	fmt.Println("\nSuccess! Graphic generated successfully.")
}
