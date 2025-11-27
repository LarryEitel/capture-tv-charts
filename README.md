# TradingView Chart Capture

A simple tool to automatically capture screenshots from your TradingView charts for use with [QuantCrawler](https://quantcrawler.com).

## What is QuantCrawler?

[QuantCrawler](https://quantcrawler.com) is an AI-powered trading chart analysis tool that helps traders identify setups, patterns, and opportunities across multiple timeframes. Simply upload your charts and receive detailed technical analysis in seconds.

This capture tool is a **companion utility** that automates the process of taking screenshots from your TradingView charts, making it easy to quickly gather the images you need for QuantCrawler analysis.

**Try QuantCrawler:** [quantcrawler.com](https://quantcrawler.com)

## Requirements

- Google Chrome browser installed
- TradingView account (free or paid)

## Files

- `capture-tv-charts.exe` - The main executable
- `charts_config.json` - Configuration file (edit this with your chart URLs)

## Setup

1. Place both files in the same folder
2. Edit `charts_config.json` with your TradingView chart URLs and symbol
3. Run `capture-tv-charts.exe`

## Configuration

Edit `charts_config.json`:

```json
{
    "symbol": "NQ",
    "mode": "scalping",
    "modes": {
        "scalping": {
            "charts": [
                {"url": "https://www.tradingview.com/chart/YOUR_CHART_ID/", "filename": "m15.png", "timeframe": "15m"},
                {"url": "https://www.tradingview.com/chart/YOUR_CHART_ID/", "filename": "m5.png", "timeframe": "5m"},
                {"url": "https://www.tradingview.com/chart/YOUR_CHART_ID/", "filename": "m1.png", "timeframe": "1m"}
            ]
        },
        "intraday": {
            "charts": [
                {"url": "https://www.tradingview.com/chart/YOUR_CHART_ID/", "filename": "h4.png", "timeframe": "4H"},
                {"url": "https://www.tradingview.com/chart/YOUR_CHART_ID/", "filename": "h1.png", "timeframe": "1H"},
                {"url": "https://www.tradingview.com/chart/YOUR_CHART_ID/", "filename": "m30.png", "timeframe": "30m"}
            ]
        },
        "swing": {
            "charts": [
                {"url": "https://www.tradingview.com/chart/YOUR_CHART_ID/", "filename": "d1.png", "timeframe": "1D"},
                {"url": "https://www.tradingview.com/chart/YOUR_CHART_ID/", "filename": "h4.png", "timeframe": "4H"},
                {"url": "https://www.tradingview.com/chart/YOUR_CHART_ID/", "filename": "h1.png", "timeframe": "1H"}
            ]
        }
    },
    "crop": {
        "top": 0,
        "bottom": 0,
        "left": 0,
        "right": 0
    }
}
```

### Trading Modes

The tool supports three trading modes that match QuantCrawler's analysis modes:

| Mode | Timeframes | Use Case |
|------|------------|----------|
| `scalping` | 15m / 5m / 1m | Quick trades, short-term setups |
| `intraday` | 4H / 1H / 30m | Day trading, medium-term setups |
| `swing` | 1D / 4H / 1H | Multi-day positions, longer-term setups |

To switch modes, change the `"mode"` field in the config file.

### Setting Up Your TradingView Charts

Before using this tool, you need to create dedicated charts in TradingView for each timeframe. Each chart requires its own unique URL.

#### Step 1: Create a Chart for Each Timeframe

You need **one saved chart per timeframe**. For scalping mode, create three separate charts:

| Chart Name | Timeframe Setting |
|------------|-------------------|
| `QC-M15`   | 15 minutes        |
| `QC-M5`    | 5 minutes         |
| `QC-M1`    | 1 minute          |

> **Naming Convention:** We recommend prefixing with `QC-` (QuantCrawler) followed by the timeframe. This makes charts easy to identify in your TradingView layout list.

#### Step 2: Design Clean, Legible Charts

For best results with QuantCrawler analysis, keep your charts **minimal and readable**:

- Use a clean color scheme with good contrast
- Remove unnecessary indicators and overlays
- Keep only the essential tools you need for analysis
- Ensure price labels and axes are clearly visible
- Set each chart to its designated timeframe (this is locked to the saved layout)

#### Step 3: Save Each Chart

For each timeframe:

1. Open TradingView and create a new chart (or modify an existing one)
2. Set the timeframe (e.g., 15m for your M15 chart)
3. Configure your preferred indicators and style
4. Click the **hamburger menu** (three horizontal lines) in the top-left
5. Select **Save As...** and name it (e.g., `QC-M15`)
6. Repeat for each timeframe you need

#### Step 4: Get the Shareable URL for Each Chart

Each chart has a unique URL that you'll add to the config file:

1. Open your saved chart in TradingView
2. Click the **Share** button in the top toolbar
3. In the sharing dialog, copy the **chart URL**
   (It will look like: `https://www.tradingview.com/chart/AbCdEfGh/`)
4. Paste this URL into `charts_config.json` for the corresponding timeframe

#### Example: Scalping Mode Setup

| Chart Name | Timeframe | Config Entry |
|------------|-----------|--------------|
| `QC-M15`   | 15 min    | First URL in `scalping.charts` |
| `QC-M5`    | 5 min     | Second URL in `scalping.charts` |
| `QC-M1`    | 1 min     | Third URL in `scalping.charts` |

> **Important:** Each URL must point to a different saved chart. The tool opens each URL to capture that specific timeframe.

### Configuration Options

| Field | Description |
|-------|-------------|
| `symbol` | The ticker symbol (shown on image label) |
| `mode` | Active mode: `scalping`, `intraday`, or `swing` |
| `modes` | Chart configurations for each trading mode |
| `url` | Your TradingView chart URL |
| `filename` | Output filename for the screenshot |
| `timeframe` | Timeframe label (shown on image label) |
| `crop` | Pixels to trim from edges (optional) |

## Usage

1. Double-click `capture-tv-charts.exe` or run from command line
2. A Chrome window will open automatically
3. **First run only:** Log into TradingView when prompted
4. The tool will capture each chart for the selected mode
5. Each image will have a label showing the timeframe and symbol (e.g., "15m NQ")

## Output

Screenshots are saved to a `charts` folder in the same directory.

**Scalping mode:**
- `charts/m15.png`
- `charts/m5.png`
- `charts/m1.png`

**Intraday mode:**
- `charts/h4.png`
- `charts/h1.png`
- `charts/m30.png`

**Swing mode:**
- `charts/d1.png`
- `charts/h4.png`
- `charts/h1.png`

## First Run Notes

- On first run, you'll need to log into TradingView in the browser window that opens
- Your login session is saved in `.browser_profile_go` folder
- Future runs will use the saved session (no login required)
- If you see any "Got it!" tooltips, click them once - they won't appear again

## Troubleshooting

**Chrome doesn't open:**
- Make sure Google Chrome is installed in the default location
- The tool looks for Chrome at `C:\Program Files\Google\Chrome\Application\chrome.exe`

**Charts don't load:**
- Check your internet connection
- Verify the chart URLs are correct
- Make sure you're logged into TradingView

**Login session expired:**
- Delete the `.browser_profile_go` folder
- Run again and log in fresh

## Using with QuantCrawler

Once you've captured your charts, you can analyze them with QuantCrawler:

1. Go to [quantcrawler.com/dashboard](https://quantcrawler.com/dashboard)
2. Log in to your account
3. Select the trading mode that matches your charts (Scalping, Intraday, or Swing)
4. Enter the ticker symbol that these charts represent
5. Click the upload button (to the left of the input field)
6. Select the three chart images from the `charts` folder
7. The charts will be loaded into the prompt
8. Click **Analyze** to get your analysis

## Distribution

To share with others, provide:
1. `capture-tv-charts.exe`
2. `charts_config.json`
3. This README

The user only needs Chrome installed - no other dependencies required.

## Contributing

Contributions are welcome! Please submit issues and pull requests on GitHub.

- **Report bugs:** [GitHub Issues](https://github.com/LarryEitel/capture-tv-charts/issues)
- **Submit PRs:** Fork the repo and submit a pull request
- **Feature requests:** Open an issue to discuss new features

## License

MIT License - Copyright (c) 2025 Larry Eitel. See [LICENSE](LICENSE) for details.

## Links

- **QuantCrawler:** [quantcrawler.com](https://quantcrawler.com) — AI-powered trading chart analysis
- **GitHub:** [github.com/LarryEitel/capture-tv-charts](https://github.com/LarryEitel/capture-tv-charts)

---

A companion tool for [QuantCrawler](https://quantcrawler.com) by Larry Eitel
