package casepolice

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
)

const DisableKey = "@case-police-disable"

var ignoreRegex = regexp.MustCompile(`@case-police-ignore\s+([^\s]+)`)

// Change represents a single casing correction.
type Change struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Index int    `json:"index"`
}

// Result is returned by Replace.
type Result struct {
	Code    string   `json:"code"`
	Changed []Change `json:"changed"`
}

// DefaultDict contains common software, brand, product, and abbreviation casings
// matching the behavior of @ohmycv/case-police.
var DefaultDict = map[string]string{
	// Software & Languages
	"javascript":   "JavaScript",
	"typescript":   "TypeScript",
	"coffeescript": "CoffeeScript",
	"actionscript": "ActionScript",
	"ecmascript":   "ECMAScript",
	"applescript":  "AppleScript",
	"powershell":   "PowerShell",
	"postscript":   "PostScript",
	"nodejs":       "Node.js",
	"node.js":      "Node.js",
	"nextjs":       "Next.js",
	"next.js":      "Next.js",
	"nuxtjs":       "Nuxt.js",
	"nuxt.js":      "Nuxt.js",
	"vuejs":        "Vue.js",
	"vue.js":       "Vue.js",
	"reactjs":      "React.js",
	"threejs":      "Three.js",
	"expressjs":    "Express.js",
	"nestjs":       "NestJS",
	"sveltekit":    "SvelteKit",
	"graphql":      "GraphQL",
	"postgresql":   "PostgreSQL",
	"mysql":        "MySQL",
	"sqlite":       "SQLite",
	"mongodb":      "MongoDB",
	"dynamodb":     "DynamoDB",
	"cockroachdb":  "CockroachDB",
	"duckdb":       "DuckDB",
	"mariadb":      "MariaDB",
	"influxdb":     "InfluxDB",
	"clickhouse":   "ClickHouse",
	"pytorch":      "PyTorch",
	"tensorflow":   "TensorFlow",
	"scikit-learn": "scikit-learn",
	"numpy":        "NumPy",
	"scipy":        "SciPy",
	"matplotlib":   "Matplotlib",
	"opencv":       "OpenCV",
	"fastapi":      "FastAPI",
	"webpack":      "webpack",
	"esbuild":      "esbuild",
	"vitepress":    "VitePress",
	"vuepress":     "VuePress",
	"wordpress":    "WordPress",
	"tailwindcss":  "Tailwind CSS",
	"unocss":       "UnoCSS",
	"postcss":      "PostCSS",
	"webassembly":  "WebAssembly",
	"webgl":        "WebGL",
	"webgpu":       "WebGPU",
	"webrtc":       "WebRTC",
	"websocket":    "WebSocket",
	"websockets":   "WebSockets",
	"openapi":      "OpenAPI",
	"oauth":        "OAuth",
	"devops":       "DevOps",
	"mlops":        "MLOps",
	"kubernetes":   "Kubernetes",
	"docker":       "Docker",
	"terraform":    "Terraform",
	"cloudflare":   "Cloudflare",
	"supabase":     "Supabase",
	"firebase":     "Firebase",
	"latex":        "LaTeX",
	"katex":        "KaTeX",
	"bibtex":       "BibTeX",
	"markdown":     "Markdown",
	"neovim":       "Neovim",
	"vscode":       "VS Code",
	"intellij":     "IntelliJ",
	"pycharm":      "PyCharm",
	"goland":       "GoLand",
	"webstorm":     "WebStorm",
	"xcode":        "Xcode",
	"cmake":        "CMake",
	"ffmpeg":       "FFmpeg",
	"nginx":        "NGINX",
	"rabbitmq":     "RabbitMQ",
	"grpc":         "gRPC",
	"protobuf":     "Protobuf",
	"openmp":       "OpenMP",
	"opengl":       "OpenGL",
	"directx":      "DirectX",
	"pytorch3d":    "PyTorch3D",
	"huggingface":  "Hugging Face",
	"langchain":    "LangChain",
	"openai":       "OpenAI",
	"chatgpt":      "ChatGPT",
	"deepmind":     "DeepMind",

	// Brands & Platforms
	"github":      "GitHub",
	"gitlab":      "GitLab",
	"bitbucket":   "Bitbucket",
	"stackoverflow": "Stack Overflow",
	"linkedin":    "LinkedIn",
	"youtube":     "YouTube",
	"tiktok":      "TikTok",
	"whatsapp":    "WhatsApp",
	"wechat":      "WeChat",
	"paypal":      "PayPal",
	"ebay":        "eBay",
	"airbnb":      "Airbnb",
	"dropbox":     "Dropbox",
	"salesforce":  "Salesforce",
	"hubspot":     "HubSpot",
	"datadog":      "Datadog",
	"pagerduty":    "PagerDuty",
	"jetbrains":    "JetBrains",
	"atlassian":   "Atlassian",
	"vmware":      "VMware",
	"nvidia":      "NVIDIA",
	"amd":         "AMD",
	"macos":       "macOS",
	"ios":         "iOS",
	"ipados":      "iPadOS",
	"watchos":     "watchOS",
	"tvos":        "tvOS",
	"iphone":      "iPhone",
	"ipad":        "iPad",
	"macbook":     "MacBook",
	"imac":        "iMac",
	"airpods":     "AirPods",
	"icloud":      "iCloud",
	"appstore":    "App Store",
	"playstore":   "Play Store",
	"android":     "Android",
	"ubuntu":      "Ubuntu",
	"archlinux":   "Arch Linux",
	"nixos":       "NixOS",
	"freebsd":     "FreeBSD",
	"openbsd":     "OpenBSD",
	"centos":      "CentOS",
	"redhat":      "Red Hat",
	"alibaba":     "Alibaba",
	"bytedance":   "ByteDance",
	"tencent":     "Tencent",
	"huawei":      "Huawei",
	"xiaomi":      "Xiaomi",
	"bilibili":    "Bilibili",
	"zhihu":       "Zhihu",
	"leetcode":    "LeetCode",
	"codeforces":  "Codeforces",
	"kaggle":      "Kaggle",
	"arxiv":       "arXiv",
	"overleaf":    "Overleaf",
	"figma":       "Figma",
	"notion":      "Notion",
	"linear":      "Linear",
	"vercel":      "Vercel",
	"netlify":     "Netlify",
	"heroku":      "Heroku",
	"digitalocean": "DigitalOcean",
	"linode":      "Linode",
	"hetzner":     "Hetzner",
	"fly.io":      "Fly.io",
	"aws":         "AWS",
	"gcp":         "GCP",
}

// Options configures case replacement.
type Options struct {
	Ignore []string
	Dict   map[string]string
}

// Replace corrects casing in code using DefaultDict merged with optional custom Dict.
func Replace(code string, opts Options) Result {
	if strings.Contains(code, DisableKey) {
		return Result{Code: code}
	}

	ignoreSet := make(map[string]bool)
	for _, w := range opts.Ignore {
		w = strings.TrimSpace(strings.ToLower(w))
		if w != "" {
			ignoreSet[w] = true
		}
	}
	for _, m := range ignoreRegex.FindAllStringSubmatch(code, -1) {
		if len(m) > 1 {
			for _, part := range strings.Split(m[1], ",") {
				p := strings.TrimSpace(strings.ToLower(part))
				if p != "" {
					ignoreSet[p] = true
				}
			}
		}
	}

	dict := make(map[string]string, len(DefaultDict)+len(opts.Dict))
	for k, v := range DefaultDict {
		dict[strings.ToLower(k)] = v
	}
	for k, v := range opts.Dict {
		dict[strings.ToLower(k)] = v
	}

	keys := make([]string, 0, len(dict))
	for k := range dict {
		keys = append(keys, k)
	}
	// Sort longer keys first so multi-part tokens match before shorter prefixes.
	sort.Slice(keys, func(i, j int) bool {
		if len(keys[i]) != len(keys[j]) {
			return len(keys[i]) > len(keys[j])
		}
		return keys[i] < keys[j]
	})

	escaped := make([]string, len(keys))
	for i, k := range keys {
		escaped[i] = regexp.QuoteMeta(k)
	}
	pattern := regexp.MustCompile(`(?i)\b(` + strings.Join(escaped, "|") + `)\b`)

	var changed []Change
	matches := pattern.FindAllStringIndex(code, -1)
	if len(matches) == 0 {
		return Result{Code: code}
	}

	var out strings.Builder
	out.Grow(len(code))
	last := 0

	for _, loc := range matches {
		start, end := loc[0], loc[1]
		from := code[start:end]

		out.WriteString(code[last:start])
		last = end

		if hasAdjacentNonASCII(code, start, end) {
			out.WriteString(from)
			continue
		}

		// Match original case-police behavior: only correct mixed-case words
		// (must have at least one uppercase and one lowercase letter) so all-lowercase
		// identifiers/URLs and ALL-CAPS acronyms aren't blindly rewritten.
		if !hasUpperAndLower(from) {
			out.WriteString(from)
			continue
		}

		lower := strings.ToLower(from)
		if ignoreSet[lower] {
			out.WriteString(from)
			continue
		}

		to, ok := dict[lower]
		if !ok || to == from {
			out.WriteString(from)
			continue
		}

		changed = append(changed, Change{
			From:  from,
			To:    to,
			Index: start,
		})
		out.WriteString(to)
	}
	out.WriteString(code[last:])

	return Result{
		Code:    out.String(),
		Changed: changed,
	}
}

func hasUpperAndLower(s string) bool {
	hasUpper, hasLower := false, false
	for _, r := range s {
		if unicode.IsUpper(r) {
			hasUpper = true
		} else if unicode.IsLower(r) {
			hasLower = true
		}
		if hasUpper && hasLower {
			return true
		}
	}
	return false
}

func hasAdjacentNonASCII(code string, start, end int) bool {
	if start > 0 && code[start-1] >= 0x80 {
		return true
	}
	if end < len(code) && code[end] >= 0x80 {
		return true
	}
	return false
}
