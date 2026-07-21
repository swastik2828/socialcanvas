# SocialCanvas CLI 🎨

![Go Version](https://img.shields.io/badge/Go-1.20+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-blue.svg?style=for-the-badge)
![Version](https://img.shields.io/badge/Version-1.0.0-success?style=for-the-badge)

**SocialCanvas CLI** is a blazing-fast, dependency-free command-line application written in Go that generates professional, high-quality social media graphics directly from your terminal. 

Built with modern digital branding in mind, it leverages native 2D rendering to produce stunning visuals featuring **glassmorphism**, **gradient meshes**, and **neon glow effects**. 

---

## ✨ Features

- **Zero External Dependencies:** No cloud APIs, no subscriptions, no headless browsers. It renders natively using Go.
- **Premium Aesthetics:** Out-of-the-box support for futuristic, dark-mode styling with translucent glass cards and electric accents.
- **Smart Typography:** Automatic text wrapping, font scaling, and alignment for pristine title and subtitle layouts.
- **Platform Ready:** Pixel-perfect templates for **LinkedIn**, **Twitter/X**, **Instagram**, and **YouTube**.
- **Branding Support:** Instantly drop in custom backgrounds and company logos.

---

## 🚀 Installation

### 1. Clone the repository
```bash
git clone https://github.com/yourusername/socialcanvas.git
cd socialcanvas
```

### 2. Download Required Fonts
SocialCanvas requires standard `.ttf` fonts to render text beautifully. 
Create an `assets/fonts/` directory and download your preferred fonts (e.g., Inter or Roboto):
```bash
mkdir -p assets/fonts
curl -o assets/fonts/bold.ttf https://raw.githubusercontent.com/google/fonts/main/ofl/inter/static/Inter-Bold.ttf
curl -o assets/fonts/regular.ttf https://raw.githubusercontent.com/google/fonts/main/ofl/inter/static/Inter-Regular.ttf
```

### 3. Build the binary
```bash
go build -o socialcanvas cmd/socialcanvas/main.go
```

---

## 🛠️ Usage

### Generate a Graphic
The `generate` command is the core engine of SocialCanvas. 

```bash
./socialcanvas generate \
  --title "Building a Premium CLI in Go" \
  --subtitle "Zero dependencies. 100% pure glassmorphism and neon rendering." \
  --author "TechSpread" \
  --logo logo.png \
  --template linkedin \
  --theme cyber \
  --output premium_showcase.png
```

### Available Flags

| Flag | Short | Required | Description |
|------|-------|----------|-------------|
| `--title` | `-t` | **Yes** | The main heading of your post |
| `--template` | | **Yes** | `linkedin`, `twitter`, `instagram`, `youtube` |
| `--subtitle` | `-s` | No | Secondary text below the title |
| `--author` | `-a` | No | Name or handle for the footer |
| `--theme` | | No | `cyber`, `midnight`, `dark` (Default: cyber) |
| `--logo` | | No | Path to a `.png` logo file |
| `--background`| | No | Path to a custom background image |
| `--output` | `-o` | No | Output file path (Default: `output/post.png`) |

### Explore Templates & Themes
List all built-in dimensions and color palettes:
```bash
./socialcanvas templates
```

---

## 📂 Project Structure

```text
socialcanvas/
├── cmd/
│   └── socialcanvas/
│       └── main.go           # CLI Entrypoint
├── internal/
│   ├── cli/                  # Cobra command definitions
│   ├── models/               # Themes and Templates structures
│   └── render/               # Core gg rendering engine (Glassmorphism, Text Wrapping)
├── assets/
│   └── fonts/                # .ttf font files (bold.ttf, regular.ttf)
├── output/                   # Default output directory
├── go.mod
└── go.sum
```

---

## 🗺️ Roadmap (V2)

- [ ] **Batch Generation:** Read from a `.csv` file to generate multiple graphics simultaneously.
- [ ] **YAML Configuration:** Define complex layouts and brand guidelines via a config file.
- [ ] **SVG Export:** Support vector graphics output alongside PNG.
- [ ] **Docker Image:** Run generation seamlessly in CI/CD pipelines.

---

## 🤝 Contributing
Contributions, issues, and feature requests are welcome! 
Feel free to check the [issues page](https://github.com/swastik2828/socialcanvas/issues).
