# Go My CV!

A pure Go CLI tool and REST API for writing, managing, and exporting Markdown resumes — inspired by [Renovamen/oh-my-cv](https://github.com/Renovamen/oh-my-cv).

---

## Quick Install (Linux)

Install `go-my-cv` anywhere on Linux with a single command (requires Go 1.22+):

```bash
curl -fsSL https://raw.githubusercontent.com/DenHafiz69/go-my-cv/main/install.sh | bash
```

Custom install directory:

```bash
INSTALL_DIR=/usr/local/bin curl -fsSL https://raw.githubusercontent.com/DenHafiz69/go-my-cv/main/install.sh | sudo -E bash
```

> **Note for PDF export:** `go-my-cv build` uses headless Chromium / Google Chrome (`chromium`, `google-chrome`, `brave-browser`, or `GOMYCV_CHROME_BIN`) to render A4 / US Letter PDFs. HTML export has zero external dependencies.

---

## CLI Usage

```bash
# 1. Create a starter Markdown resume in the current directory
go-my-cv init resume.md

# 2. Export to PDF or standalone HTML
go-my-cv build resume.md -o resume.pdf
go-my-cv build resume.md -o resume.html --paper letter --theme "#2563eb"

# 3. Auto-fix tech/brand casing (e.g. Github -> GitHub, Typescript -> TypeScript)
go-my-cv fix-case resume.md -w

# 4. Manage multiple resumes in ~/.local/share/go-my-cv
go-my-cv new "Software Engineer" -f resume.md
go-my-cv list
go-my-cv edit 1
go-my-cv build 1 -o swe_resume.pdf
go-my-cv duplicate 1
go-my-cv delete 2

# 5. Import / export Oh My CV compatible JSON backups (v1 format)
go-my-cv export-json -o backup.json
go-my-cv import backup.json
```

### Go REST API Mode

```bash
# Start the Go REST API server
go-my-cv serve --host 127.0.0.1 --port 8080

# Point the CLI at any running go-my-cv API server
go-my-cv --api http://127.0.0.1:8080 list
# or set it in your shell:
export GOMYCV_API_URL=http://127.0.0.1:8080
go-my-cv list
```

---

## Go REST API Endpoints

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

## Credits

- [Renovamen/oh-my-cv](https://github.com/Renovamen/oh-my-cv)
- [billryan/resume](https://github.com/billryan/resume)

## License

[GPL-3.0](LICENSE)
