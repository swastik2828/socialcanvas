# SocialCanvas CLI 🎨

![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-blue.svg?style=for-the-badge)
![Version](https://img.shields.io/badge/Version-2.0-success?style=for-the-badge)

**SocialCanvas CLI** is a Go-based image generation tool for building polished social media graphics from the terminal. It renders high-quality PNGs using the native GG renderer and supports YAML-driven composition, custom backgrounds, typography, logos, and dark neon-inspired themes.

The current version focuses on a streamlined workflow: define a template in YAML, point the renderer at your assets, and generate a production-ready banner or profile card in a single command.

---

## ✨ What’s New in v2

- **YAML-driven layouts** for titles, subtitles, summaries, logos, and safe-area positioning
- **Background image support** using a local image file such as `dark_neon_glow.jpeg`
- **Flexible theme colors** for accent, title, and subtitle text
- **Canvas-aware safe-area rendering** so content stays inside the background frame
- **PNG export** with polished overlays and clear text hierarchy

---

## 🚀 Installation

### 1. Clone the repository
```bash
git clone https://github.com/swastik2828/socialcanvas.git
cd socialcanvas
```

### 2. Install dependencies
```bash
go mod download
```

### 3. Build the binary
```bash
go build -o socialcanvas ./cmd/socialcanvas
```

---

## 🛠️ Usage

### Generate an image from a YAML template
The current workflow uses a configuration file:

```bash
./socialcanvas -config template.yaml
```

Example template:
```yaml
canvas:
  width: 1200
  height: 630

theme:
  background_image: "dark_neon_glow.jpeg"
  accent: "#00E5FF"
  primary_text: "#FFFFFF"
  secondary_text: "#A78BFA"

layout:
  padding: 72
  safe_area:
    x: 88
    y: 72
    width: 1024
    height: 486

title:
  text: "Swastik Singh"
  font: "assets/fonts/static/Roboto-Bold.ttf"
  size: 76
  x: 320
  y: 220

subtitle:
  text: "Full-stack web developer • Golang developer • UI/UX builder"
  font: "assets/fonts/static/Roboto-Regular.ttf"
  size: 28
  x: 324
  y: 300

summary:
  text: "Building fast, modern, and polished digital experiences with clean architecture and thoughtful design."
  font: "assets/fonts/static/Roboto-Light.ttf"
  size: 24
  x: 324
  y: 360

logo:
  path: "logo.jpg"
  x: 108
  y: 128
  width: 180
  height: 180
```

### Output
The rendered image is written to the configured output path, defaulting to:
```text
output.png
```

---

## 📁 Project Structure

```text
socialcanvas/
├── cmd/
│   └── socialcanvas/
│       └── main.go                 # Entry point for the CLI
├── internal/
│   ├── asset/                     # Image loading and caching
│   ├── cli/                       # Cobra command definitions
│   ├── components/                # Reusable renderable components
│   ├── export/                    # PNG export logic
│   ├── layout/                    # Layout helpers
│   ├── models/                    # Template/theme definitions
│   ├── render/                    # Core GG-based image rendering engine
│   ├── theme/                     # Theme helpers
│   └── typography/                # Typography rendering helpers
├── assets/
│   ├── fonts/                     # Local font files used for rendering
│   └── static/                    # Any bundled static assets
├── output/                        # Generated images
├── template.yaml                  # Example YAML configuration
├── go.mod
└── go.sum
```

---

## 🧩 Supported Configuration

The renderer currently supports:

- `canvas.width` and `canvas.height`
- `theme.background_image`, `accent`, `primary_text`, and `secondary_text`
- `layout.padding` and `layout.safe_area`
- `title`, `subtitle`, `summary`, and `logo` sections with positioning and size values

---

## 🗺️ Roadmap

- [ ] Batch generation from files or datasets
- [ ] More reusable templates and presets
- [ ] SVG export support
- [ ] Docker-based rendering workflow

---

## 🤝 Contributing

Contributions, bug reports, and feature requests are welcome. Feel free to open an issue or submit a pull request.
