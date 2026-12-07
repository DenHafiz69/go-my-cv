# Go My CV! (Oh My CV! Go API & CLI)

Microsoft Word and LaTeX are too overkill for a resume. Write it in Markdown — from the **Oh My CV! web app**, from your **terminal CLI**, or via the **Go REST API**.

Built on top of [Renovamen/oh-my-cv](https://github.com/Renovamen/oh-my-cv).

---

## Quick Install (Linux)

Install the `go-my-cv` CLI anywhere on Linux with a single command:

```bash
curl -fsSL https://raw.githubusercontent.com/DenHafiz69/go-my-cv/main/install.sh | bash
```

Optional environment variables:

```bash
# Install to a custom directory (defaults to ~/.local/bin, or /usr/local/bin when root)
INSTALL_DIR=/usr/local/bin curl -fsSL https://raw.githubusercontent.com/DenHafiz69/go-my-cv/main/install.sh | sudo -E bash

# Install a specific release tag
VERSION=v0.1.0 curl -fsSL https://raw.githubusercontent.com/DenHafiz69/go-my-cv/main/install.sh | bash
```

`install.sh` automatically downloads the prebuilt release binary for your architecture (`amd64` / `arm64`), or falls back to building from source if Go is installed.

> **Note for PDF export:** `go-my-cv build` uses headless Chromium / Google Chrome (`chromium`, `google-chrome`, `brave-browser`, or `GOMYCV_CHROME_BIN`) to render pixel-accurate A4 / US Letter PDFs. HTML export has zero external dependencies.

---

## CLI Usage

```bash
# 1. Create a starter Oh My CV Markdown resume in the current directory
go-my-cv init resume.md

# 2. Export to PDF or standalone HTML
go-my-cv build resume.md -o resume.pdf
go-my-cv build resume.md -o resume.html --paper letter --theme "#2563eb"

# 3. Auto-fix tech/brand casing (e.g. Github -> GitHub, Typescript -> TypeScript)
go-my-cv fix-case resume.md -w

# 4. Manage multiple resumes in your local store (~/.local/share/go-my-cv)
go-my-cv new "Software Engineer" -f resume.md
go-my-cv list
go-my-cv edit 1
go-my-cv build 1 -o swe_resume.pdf
go-my-cv duplicate 1
go-my-cv delete 2

# 5. Import / export Oh My CV web app JSON backups (v1 format)
go-my-cv export-json -o backup.json
go-my-cv import backup.json
```

### Talk to a Remote or Local Go API Server

```bash
# Start the Go REST API server (also serves site/.output/public if built)
go-my-cv serve --host 127.0.0.1 --port 8080

# Point the CLI at any running go-my-cv API server
go-my-cv --api http://127.0.0.1:8080 list
# or set it once in your shell:
export GOMYCV_API_URL=http://127.0.0.1:8080
go-my-cv list
```

---

## Go REST API Endpoints

When running `go-my-cv serve`, the following Go HTTP API endpoints are available:

| Method | Endpoint | Description |
| --- | --- | --- |
| `GET` | `/api/health` | Health check and version |
| `GET` | `/api/resumes` | List all stored resumes |
| `POST` | `/api/resumes` | Create a new resume |
| `GET` | `/api/resumes/{id}` | Get a resume by ID |
| `PUT` | `/api/resumes/{id}` | Update a resume |
| `DELETE` | `/api/resumes/{id}` | Delete a resume |
| `POST` | `/api/resumes/{id}/duplicate` | Duplicate a resume |
| `GET` | `/api/resumes/{id}/html` | Render stored resume as standalone HTML |
| `GET` | `/api/resumes/{id}/pdf` | Render stored resume as PDF |
| `GET` | `/api/resumes/{id}/markdown` | Download raw Markdown |
| `POST` | `/api/render/html` | Stateless render `{markdown, css, styles}` to HTML |
| `POST` | `/api/render/pdf` | Stateless render `{markdown, css, styles}` to PDF |
| `POST` | `/api/case-police` | Run case-police `{code, ignore, dict}` |
| `GET` | `/api/backup` | Export Oh My CV compatible JSON backup |
| `POST` | `/api/backup` | Import Oh My CV compatible JSON backup (`?replace=true` optional) |

---

## Features

- Full Oh My CV Markdown compatibility:
  - YAML frontmatter header (`name`, `header` items with `link` & `newLine`)
  - Definition lists (`~` and `:` syntax) with automatic flexbox alignment
  - Cross-references (`[~P1]: ...` and `[~P1]`)
  - LaTeX commands (`\newpage`, `\\[10px]`) and KaTeX math (`$...$`, `$$...$$`)
  - Iconify icons (`<span class="iconify" data-icon="..."></span>`)
  - Automatic smart-pages pagination for A4 and US Letter
  - Case-police automatic casing correction
- Local-first storage compatible with Oh My CV's JSON backup format
- Existing Oh My CV Nuxt/Vue web app preserved in `site/` and `packages/` (`pnpm dev` / `pnpm build`)

---

## Credits

- [Renovamen/oh-my-cv](https://github.com/Renovamen/oh-my-cv)
- [billryan/resume](https://github.com/billryan/resume)

## License

[GPL-3.0](LICENSE)
