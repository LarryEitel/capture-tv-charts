// TradingView Chart Capture
// A tool to automatically capture screenshots from TradingView charts
// for use with QuantCrawler analysis.
//
// Copyright (c) 2025 Larry Eitel
// Licensed under the MIT License - see LICENSE file for details
//
// Repository: https://github.com/LarryEitel/capture-tv-charts
// Website:    https://quantcrawler.com
//
// Contributions welcome! Please submit issues and pull requests on GitHub.

package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

const (
	version    = "1.0.0"
	repoURL    = "https://github.com/LarryEitel/capture-tv-charts"
	websiteURL = "https://quantcrawler.com"
)

type ChartConfig struct {
	URL       string `json:"url"`
	Filename  string `json:"filename"`
	Timeframe string `json:"timeframe"`
}

type ModeConfig struct {
	Charts []ChartConfig `json:"charts"`
}

type Config struct {
	Symbol    string                `json:"symbol"`
	Mode      string                `json:"mode"`
	Modes     map[string]ModeConfig `json:"modes"`
	OutputDir string                `json:"output_dir"`
	Crop      CropConfig            `json:"crop"`
}

type CropConfig struct {
	Top    int `json:"top"`
	Bottom int `json:"bottom"`
	Left   int `json:"left"`
	Right  int `json:"right"`
}

var config *Config
var configPath string
var activeCharts []ChartConfig

func main() {
	// Check for flags
	if len(os.Args) > 1 {
		arg := strings.ToLower(os.Args[1])
		if arg == "--help" || arg == "-h" || arg == "help" || arg == "/?" {
			printHelp()
			return
		}
		if arg == "--version" || arg == "-v" || arg == "version" {
			printVersion()
			return
		}
	}

	var err error
	configPath = filepath.Join(getConfigDir(), "charts_config.json")

	// Load config
	config, err = loadConfig()
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	// Interactive mode selection
	selectedMode := selectMode()
	if selectedMode != config.Mode {
		config.Mode = selectedMode
		saveConfig() // Remember the selected mode
	}

	// Validate the selected mode has proper URLs
	if err := validateMode(selectedMode); err != nil {
		fmt.Printf("\nError: %s\n", err)
		fmt.Println("\nPlease edit charts_config.json and add your TradingView chart URLs.")
		fmt.Println("See README.md for instructions on finding your chart URLs.")
		waitForEnter()
		return
	}

	// Get charts for the selected mode
	activeCharts = config.Modes[selectedMode].Charts

	// Create output directory
	if err := os.MkdirAll(config.OutputDir, 0755); err != nil {
		log.Fatalf("Error creating output directory: %v", err)
	}

	fmt.Println()
	fmt.Println("========================================")
	fmt.Println("  TradingView Chart Capture")
	fmt.Println("========================================")
	fmt.Printf("  Symbol: %s\n", config.Symbol)
	fmt.Printf("  Mode:   %s\n", config.Mode)
	fmt.Printf("  Output: %s\n", config.OutputDir)
	fmt.Println("========================================")
	fmt.Println()

	// Set up Chrome options - suppress noisy logging
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", false),
		chromedp.Flag("disable-gpu", false),
		chromedp.Flag("window-size", "1920,1080"),
		chromedp.Flag("new-window", true),
		chromedp.Flag("log-level", "3"),
		chromedp.UserDataDir(filepath.Join(getConfigDir(), ".browser_profile_go")),
	)

	allocCtx, allocCancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer allocCancel()

	ctx, ctxCancel := chromedp.NewContext(allocCtx, chromedp.WithLogf(func(string, ...interface{}) {}))
	defer ctxCancel()

	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	// Capture each chart
	successCount := 0
	for _, chart := range activeCharts {
		fmt.Printf("[%s] Loading %s\n", chart.Timeframe, chart.URL)

		outputPath := filepath.Join(config.OutputDir, chart.Filename)

		err := captureChart(ctx, chart.URL, outputPath, chart.Timeframe)
		if err != nil {
			fmt.Printf("    Error: %v\n", err)
			continue
		}

		fmt.Printf("    Saved: %s\n", outputPath)
		successCount++
	}

	// Print completion message and next steps
	fmt.Println()
	fmt.Println("========================================")
	if successCount == len(activeCharts) {
		fmt.Printf("  SUCCESS! Captured %d charts\n", successCount)
	} else {
		fmt.Printf("  Captured %d of %d charts\n", successCount, len(activeCharts))
	}
	fmt.Println("========================================")
	fmt.Println()
	fmt.Println("NEXT STEPS:")
	fmt.Println("  1. Go to quantcrawler.com/dashboard")
	fmt.Println("  2. Select the '" + config.Mode + "' trading mode")
	fmt.Println("  3. Enter ticker: " + config.Symbol)
	fmt.Println("  4. Click the upload button and select your charts from:")
	fmt.Printf("     %s\n", config.OutputDir)
	fmt.Println("  5. Click 'Analyze' to get your analysis")
	fmt.Println()

	waitForEnter()
}

func printHelp() {
	fmt.Println()
	fmt.Println("========================================")
	fmt.Println("  TradingView Chart Capture v" + version)
	fmt.Println("========================================")
	fmt.Println()
	fmt.Println("DESCRIPTION:")
	fmt.Println("  Captures screenshots from your TradingView charts")
	fmt.Println("  for use with QuantCrawler analysis.")
	fmt.Println()
	fmt.Println("USAGE:")
	fmt.Println("  capture-tv-charts.exe          Run the chart capture tool")
	fmt.Println("  capture-tv-charts.exe --help   Show this help message")
	fmt.Println("  capture-tv-charts.exe --version   Show version info")
	fmt.Println()
	fmt.Println("SETUP:")
	fmt.Println("  1. Edit charts_config.json with your TradingView chart URLs")
	fmt.Println("  2. Set your ticker symbol (e.g., \"NQ\", \"ES\", \"MGC\")")
	fmt.Println("  3. Run capture-tv-charts.exe")
	fmt.Println("  4. Select your trading mode (scalping, intraday, swing)")
	fmt.Println("  5. Log into TradingView if prompted (first run only)")
	fmt.Println()
	fmt.Println("TRADING MODES:")
	fmt.Println("  scalping  - 15m / 5m / 1m   (short-term trades)")
	fmt.Println("  intraday  - 4H / 1H / 30m   (day trading)")
	fmt.Println("  swing     - 1D / 4H / 1H    (multi-day positions)")
	fmt.Println()
	fmt.Println("CONFIGURATION FILE: charts_config.json")
	fmt.Println("  - symbol: Your ticker symbol")
	fmt.Println("  - mode: Last used mode (auto-saved)")
	fmt.Println("  - modes: Chart URLs for each trading mode")
	fmt.Println()
	fmt.Println("MORE INFO:")
	fmt.Println("  QuantCrawler: " + websiteURL)
	fmt.Println("  GitHub:       " + repoURL)
	fmt.Println("  License:      MIT (open source)")
	fmt.Println()
	fmt.Println("Contributions welcome! Submit issues and PRs on GitHub.")
	fmt.Println()
}

func printVersion() {
	fmt.Println()
	fmt.Println("TradingView Chart Capture")
	fmt.Println("  Version:     " + version)
	fmt.Println("  QuantCrawler: " + websiteURL)
	fmt.Println("  GitHub:      " + repoURL)
	fmt.Println("  License:     MIT")
	fmt.Println()
	fmt.Println("A companion tool for QuantCrawler")
	fmt.Println()
}

func selectMode() string {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println()
	fmt.Println("Select trading mode:")
	fmt.Println("  [1] Scalping  (15m / 5m / 1m)")
	fmt.Println("  [2] Intraday  (4H / 1H / 30m)")
	fmt.Println("  [3] Swing     (1D / 4H / 1H)")
	fmt.Println()

	// Show current/default mode
	defaultNum := "1"
	switch config.Mode {
	case "scalping":
		defaultNum = "1"
	case "intraday":
		defaultNum = "2"
	case "swing":
		defaultNum = "3"
	}

	fmt.Printf("Enter choice [%s]: ", defaultNum)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	if input == "" {
		input = defaultNum
	}

	switch input {
	case "1", "scalping":
		return "scalping"
	case "2", "intraday":
		return "intraday"
	case "3", "swing":
		return "swing"
	default:
		fmt.Println("Invalid choice, using default (scalping)")
		return "scalping"
	}
}

func validateMode(mode string) error {
	modeConfig, exists := config.Modes[mode]
	if !exists {
		return fmt.Errorf("mode '%s' not found in config", mode)
	}

	if len(modeConfig.Charts) == 0 {
		return fmt.Errorf("no charts configured for '%s' mode", mode)
	}

	if len(modeConfig.Charts) != 3 {
		return fmt.Errorf("'%s' mode requires exactly 3 charts, found %d", mode, len(modeConfig.Charts))
	}

	for i, chart := range modeConfig.Charts {
		if chart.URL == "" || strings.Contains(chart.URL, "YOUR_CHART_ID") {
			return fmt.Errorf("chart %d (%s) in '%s' mode has no valid URL configured", i+1, chart.Timeframe, mode)
		}
	}

	return nil
}

func saveConfig() {
	data, err := json.MarshalIndent(config, "", "    ")
	if err != nil {
		return
	}
	os.WriteFile(configPath, data, 0644)
}

func waitForEnter() {
	fmt.Print("Press Enter to exit...")
	bufio.NewReader(os.Stdin).ReadBytes('\n')
}

func loadConfig() (*Config, error) {
	defaultConfig := &Config{
		Symbol: "NQ",
		Mode:   "scalping",
		Modes: map[string]ModeConfig{
			"scalping": {
				Charts: []ChartConfig{
					{URL: "https://www.tradingview.com/chart/YOUR_CHART_ID/", Filename: "m15.png", Timeframe: "15m"},
					{URL: "https://www.tradingview.com/chart/YOUR_CHART_ID/", Filename: "m5.png", Timeframe: "5m"},
					{URL: "https://www.tradingview.com/chart/YOUR_CHART_ID/", Filename: "m1.png", Timeframe: "1m"},
				},
			},
			"intraday": {
				Charts: []ChartConfig{
					{URL: "https://www.tradingview.com/chart/YOUR_CHART_ID/", Filename: "h4.png", Timeframe: "4H"},
					{URL: "https://www.tradingview.com/chart/YOUR_CHART_ID/", Filename: "h1.png", Timeframe: "1H"},
					{URL: "https://www.tradingview.com/chart/YOUR_CHART_ID/", Filename: "m30.png", Timeframe: "30m"},
				},
			},
			"swing": {
				Charts: []ChartConfig{
					{URL: "https://www.tradingview.com/chart/YOUR_CHART_ID/", Filename: "d1.png", Timeframe: "1D"},
					{URL: "https://www.tradingview.com/chart/YOUR_CHART_ID/", Filename: "h4.png", Timeframe: "4H"},
					{URL: "https://www.tradingview.com/chart/YOUR_CHART_ID/", Filename: "h1.png", Timeframe: "1H"},
				},
			},
		},
		OutputDir: filepath.Join(getConfigDir(), "charts"),
		Crop:      CropConfig{},
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			defaultData, _ := json.MarshalIndent(defaultConfig, "", "    ")
			os.WriteFile(configPath, defaultData, 0644)
			fmt.Printf("Created default config at: %s\n", configPath)
			fmt.Println("Please edit it with your TradingView chart URLs and run again.")
			waitForEnter()
			os.Exit(0)
		}
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	if cfg.OutputDir == "" {
		cfg.OutputDir = filepath.Join(getConfigDir(), "charts")
	}
	if cfg.Symbol == "" {
		cfg.Symbol = "UNKNOWN"
	}
	if cfg.Mode == "" {
		cfg.Mode = "scalping"
	}

	return &cfg, nil
}

func getConfigDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

func captureChart(ctx context.Context, url, outputPath, timeframe string) error {
	var buf []byte

	err := chromedp.Run(ctx,
		chromedp.Navigate(url),
		chromedp.WaitVisible("canvas", chromedp.ByQuery),
		chromedp.Sleep(2*time.Second),
	)
	if err != nil {
		return err
	}

	// Dismiss popups
	for i := 0; i < 3; i++ {
		chromedp.Run(ctx,
			chromedp.Evaluate(`
				const buttons = document.querySelectorAll('button');
				for (const btn of buttons) {
					const text = btn.textContent || btn.innerText || '';
					if (text.includes('Got it')) {
						btn.click();
					}
				}
				document.querySelectorAll('[class*="toast"] button, [class*="popup"] button, [class*="hint"] button, [class*="tooltip"] button').forEach(el => el.click());
				document.querySelectorAll('.tv-dialog__close, [aria-label="Close"], [data-name="close"]').forEach(el => el.click());
			`, nil),
		)
		chromedp.Run(ctx, chromedp.Sleep(300*time.Millisecond))
	}

	for i := 0; i < 3; i++ {
		chromedp.Run(ctx,
			chromedp.KeyEvent("\x1b"),
			chromedp.Sleep(150*time.Millisecond),
		)
	}

	chromedp.Run(ctx,
		chromedp.ActionFunc(func(ctx context.Context) error {
			chromedp.Click(`canvas`, chromedp.ByQuery).Do(ctx)
			return nil
		}),
		chromedp.Sleep(300*time.Millisecond),
		chromedp.KeyEvent("\x1b"),
		chromedp.Sleep(500*time.Millisecond),
	)

	err = chromedp.Run(ctx,
		chromedp.FullScreenshot(&buf, 90),
	)
	if err != nil {
		return err
	}

	img, err := decodeImage(buf)
	if err != nil {
		if writeErr := os.WriteFile(outputPath, buf, 0644); writeErr != nil {
			return writeErr
		}
		fmt.Printf("    Warning: could not decode image for labeling\n")
		return nil
	}

	labeledImg := addLabel(img, timeframe, config.Symbol)

	outFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	return png.Encode(outFile, labeledImg)
}

func decodeImage(data []byte) (image.Image, error) {
	reader := bytes.NewReader(data)

	img, err := png.Decode(reader)
	if err == nil {
		return img, nil
	}

	reader.Seek(0, io.SeekStart)
	img, err = jpeg.Decode(reader)
	if err == nil {
		return img, nil
	}

	reader.Seek(0, io.SeekStart)
	img, _, err = image.Decode(reader)
	return img, err
}

func addLabel(img image.Image, timeframe, symbol string) *image.RGBA {
	bounds := img.Bounds()
	rgba := image.NewRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			rgba.Set(x, y, img.At(x, y))
		}
	}

	label := fmt.Sprintf(" %s   %s ", timeframe, symbol)
	bgColor := color.RGBA{0, 0, 0, 220}
	textColor := color.White

	labelWidth := len(label)*7 + 10
	labelHeight := 25

	for y := 10; y < 10+labelHeight; y++ {
		for x := 10; x < 10+labelWidth; x++ {
			rgba.Set(x, y, bgColor)
		}
	}

	drawText(rgba, 15, 27, label, textColor)

	return rgba
}

func drawText(img *image.RGBA, x, y int, label string, col color.Color) {
	point := fixed.Point26_6{X: fixed.I(x), Y: fixed.I(y)}
	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(col),
		Face: basicfont.Face7x13,
		Dot:  point,
	}
	d.DrawString(label)
}
