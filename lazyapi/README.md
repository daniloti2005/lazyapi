# LazyAPI

A terminal UI for API testing, inspired by [lazygit](https://github.com/jesseduffield/lazygit) and [lazydocker](https://github.com/jesseduffield/lazydocker).

![LazyAPI](https://img.shields.io/badge/version-1.2.0-blue)
![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)
![License](https://img.shields.io/badge/license-MIT-green)

## Features

### Core
- 🚀 **HTTP Client** - GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS
- 📁 **Postman Collections** - 100% compatible with Postman Collection v2.1 format
- 🔐 **Authentication** - Basic, Bearer, API Key, OAuth2, AWS Signature v4
- 📋 **cURL Export** - Copy any request as a cURL command
- 📥 **cURL Import** - Paste any cURL command to create a request

### User Experience (v1.1)
- 🎨 **TUI** - Beautiful terminal interface with vim-style navigation
- 🌈 **Syntax Highlighting** - JSON highlighting in request/response bodies
- 🔍 **Search & Filter** - Quick search across collections and requests (`Ctrl+F`)
- 📝 **URL Autocomplete** - History-based URL suggestions
- ❓ **Help Modal** - Press `?` or `h` for keyboard shortcuts (contextual per panel)
- ✏️ **Inline Editing** - Edit headers directly in the table
- 🗑️ **Safe Delete** - Confirmation dialog before deleting items

### File Management (v1.1.12)
- 📂 **File Browser** - Navigate folders, select files (`Ctrl+O`, `Ctrl+Shift+S`)
- 🔍 **Open** - Browse and open collection JSON files with ↑/↓ navigation
- 💾 **Save As** - Browse folders, edit filename, overwrite confirmation
- ❌ **Close** - Close collection with unsaved changes warning (`Ctrl+W`)
- 🔄 **Format Conversion** - JSON ↔ YAML auto-convert when changing body format
- ✏️ **Edit Collection** - Edit collection name/description (`e` in Collections panel)
- 📊 **Status Bar** - Shows collection file path, updates on navigation, `*` for unsaved changes

### Request Editing (v1.1.10)
- ✏️ **Edit Wizard** - 3-step wizard: Basic Info → Headers → Body (`e` in Requests panel)
- ➡️ **Step Navigation** - Use `>` next step, `<` previous step
- 📝 **Body Format** - Select body format: raw/form-data/x-www-form-urlencoded
- 📋 **Headers Bulk Edit** - Edit headers as `key: value` per line
- 💾 **Save on Final Step** - F5 only appears on Step 3 (Body)

### Version History (v1.1.13)
- 📸 **Snapshots** - Automatic snapshot on every save (`Ctrl+S`)
- 🕐 **History Modal** - View and restore previous versions (`H` in Collections panel)
- ⏪ **Restore** - Restore any previous version with confirmation dialog
- 📁 **Storage** - Snapshots stored in `~/.config/lazyapi/.history/`

### Variables & Environments (v1.2)
- 🔧 **Variables** - Use `{{variable}}` syntax in URL, headers, and body
- 🌍 **Environments** - Switch between dev, staging, prod environments
- 🔐 **Scopes** - Global variables (all envs) + per-environment variables
- 📥 **Import .env** - Import variables from `.env` files (`I` key)
- ✏️ **Variable Editor** - Full CRUD for variables (`v` key)

### Configuration
- 🌍 **i18n** - English and Portuguese (pt-BR) translations
- ⚙️ **Configurable** - YAML configuration file

## Installation

### From source

```bash
git clone https://github.com/lazyapi/lazyapi.git
cd lazyapi
go build -o lazyapi .
```

### Go install

```bash
go install github.com/lazyapi/lazyapi@latest
```

## Usage

```bash
# Start LazyAPI
lazyapi

# Show version
lazyapi version
```

## Keyboard Shortcuts

### General
| Key | Action |
|-----|--------|
| `Ctrl+Q` | Quit |
| `?` or `h` | Show help modal (contextual) |
| `F1` | Show help modal (may not work in all terminals) |
| `Ctrl+C` | Force quit |
| `Esc` | Close modal / cancel / clear request |

### Navigation
| Key | Action |
|-----|--------|
| `Tab` | Next panel |
| `Shift+Tab` | Previous panel |
| `↑/↓` or `j/k` | Navigate items |
| `Enter` | Select item |

### Actions
| Key | Action |
|-----|--------|
| `Ctrl+N` | New collection/request/header |
| `Ctrl+D` | Delete selected item |
| `Ctrl+E` | Edit selected header |
| `e` | Edit collection (name/description) - Collections panel |
| `e` | Edit request wizard (3 steps) - Requests panel |
| `>` | Next step (in edit wizard) |
| `<` | Previous step (in edit wizard) |
| `f` | Format selector (Body: raw/form-data, Headers: Table/JSON/Bulk) |
| `c` | Copy request (in Requests panel) |
| `i` | Import from cURL |
| `F5` | Import (in cURL dialog) |
| `Ctrl+F` | Search/filter |
| `Ctrl+Enter` | Send request |
| `Space` | Toggle header enabled/disabled |

### File Operations (v1.1.1)
| Key | Action |
|-----|--------|
| `Ctrl+O` | Open collection file |
| `Ctrl+S` | Save collection |
| `Ctrl+Shift+S` | Save collection as |
| `Ctrl+W` | Close collection |
| `Ctrl+Shift+C` | Copy as cURL |
| `H` | Version history (Shift+H, Collections panel) |

### Variables & Environments (v1.2)
| Key | Action |
|-----|--------|
| `v` | Open variable editor |
| `I` | Import .env file (Shift+I) |
| `n` | Add variable (in editor) |
| `d` | Delete variable (in editor) |
| `q` | Close editor |

### Panel Navigation (v1.1.2)
| Key | Panel |
|-----|-------|
| `1` | Collections |
| `2` | Requests |
| `3` | URL |
| `4` | Headers |
| `5` | Body |
| `6` | Response |

## Configuration

Configuration file: `~/.config/lazyapi/config.yaml`

```yaml
gui:
  showLineNumbers: true
  wordWrap: false
  sidePanelWidth: 0.3
  language: en  # or pt-BR

defaultTimeout: 30

defaultHeaders:
  User-Agent: LazyAPI/1.0

theme:
  colorScheme: dark
  methodColors:
    get: green
    post: yellow
    put: blue
    delete: red
```

## Collections

Collections are stored in `~/.config/lazyapi/collections/` in Postman Collection v2.1 format.

### Import from Postman

Simply copy your Postman exported `.json` file to the collections directory.

### Import from cURL

1. Press `i` to open the import dialog (when focused on Collections or Requests panel)
2. Give your request a name
3. Press `Tab` or `Enter` to move to the curl input field
4. Paste your cURL command with `Ctrl+V` (supports multi-line)
5. Press `F5` to import (or `Ctrl+J`)

**Navigation in Import Dialog:**
- `Tab` / `Enter` - Move from name field to curl field
- `Shift+Tab` - Move back to name field
- `Ctrl+V` - Paste from clipboard
- `F5` - Import the curl command
- `Esc` - Cancel and close dialog

**Supported cURL options:**
- `-X, --request` - HTTP method
- `-H, --header` - Headers (including Authorization)
- `-d, --data, --data-raw, --data-binary` - Request body
- `--data-urlencode` - URL encoded data
- `-F, --form` - Form data and file uploads
- `-u, --user` - Basic authentication
- `-A, --user-agent` - User agent header
- `-e, --referer` - Referer header
- `-b, --cookie` - Cookie header
- `--compressed` - Accept-Encoding header

### Export to Postman

Collections are already in Postman format - just copy the `.json` file!

## Authentication Types

### Basic Auth
```yaml
auth:
  type: basic
  basic:
    - key: username
      value: user
    - key: password
      value: pass
```

### Bearer Token
```yaml
auth:
  type: bearer
  bearer:
    - key: token
      value: your-token-here
```

### API Key
```yaml
auth:
  type: apikey
  apikey:
    - key: key
      value: X-API-Key
    - key: value
      value: your-api-key
    - key: in
      value: header  # or query
```

### AWS Signature v4
```yaml
auth:
  type: awsv4
  awsv4:
    - key: accessKey
      value: AKIAIOSFODNN7EXAMPLE
    - key: secretKey
      value: wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY
    - key: region
      value: us-east-1
    - key: service
      value: execute-api
```

## Variables & Environments

Variables use `{{variable_name}}` syntax and are substituted in URL, headers, and body before sending requests.

### Usage
```
URL: {{base_url}}/api/users
Header: Authorization: Bearer {{token}}
Body: {"name": "{{username}}"}
```

### Variable Scopes
| Scope | Description | Priority |
|-------|-------------|----------|
| Environment | Per-environment (dev, staging, prod) | Highest |
| Global | Available in all environments | Lower |
| Collection | Defined in Postman collection file | Lowest |

### Managing Variables
1. Press `v` to open the variable editor
2. Press `n` to add a new variable
3. Enter key, value, and scope (Environment or Global)
4. Press `Enter` to save
5. Press `q` to close the editor

### Import from .env
1. Press `I` (Shift+I) to open import dialog
2. Enter the path to your `.env` file
3. Variables are imported into the current environment

### Environment Storage
Environments are stored per collection in `~/.config/lazyapi/environments/{collection}.json`

## Contributing

PRs are welcome! Please follow the patterns established in the codebase.

See [.github/copilot-instructions.md](.github/copilot-instructions.md) for architecture details and development guidelines.

## Known Bugs

| ID | Issue | Status |
|----|-------|--------|
| #1 | Tab freeze when switching panels | ✅ Fixed v1.1.1 |
| #2 | Cannot select curl field in import dialog | ✅ Fixed v1.1.1 |
| #3 | Import curl Ctrl+V/Esc/Enter issues | ✅ Fixed v1.1.1 |
| #4 | Ctrl+Enter in import curl freezes app | ✅ Fixed v1.1.1 |
| #5 | Tab freeze in import curl dialog | ✅ Fixed v1.1.2 |
| #6 | Collection desync - panels don't update when switching | ✅ Fixed v1.1.2 |
| #7 | Missing request CRUD | ✅ Fixed v1.1.3 |
| #8 | New request skips method selection | ✅ Fixed v1.1.4 |
| #9 | F1 help not working | ✅ Fixed v1.1.5 |
| #10 | Help missing contextual commands | ✅ Fixed v1.1.5 |
| #11 | F5 not creating request in modal | ✅ Fixed v1.1.6 |
| #12 | Selected request text invisible | ✅ Fixed v1.1.7 |
| #13 | Requests don't update on collection nav | ✅ Fixed v1.1.8 |
| #14 | Missing request edit and format selectors | ✅ Fixed v1.1.9 |

**Tip:** Use `?` or `h` to open contextual help. `F5` imports curl commands.

## Roadmap

- [x] **v1.0** - MVP (HTTP client, collections, auth, TUI, cURL)
- [x] **v1.1** - UX Improvements (help, delete confirmation, syntax highlighting, search)
- [x] **v1.1.1** - File Management (open, close, save, save as collection files)
- [x] **v1.1.2** - Panel Navigation (press 1-6 to jump to panels when not editing)
- [x] **v1.1.3** - Request CRUD (create/copy/delete requests with dialogs)
- [x] **v1.1.4** - New Request Method Selection (dropdown to choose HTTP method)
- [x] **v1.1.5** - Contextual Help (help shows global + panel-specific commands)
- [x] **v1.1.6** - Bug Fix (F5 creating request in new request modal)
- [x] **v1.1.7** - Bug Fix (selected text visibility in lists)
- [x] **v1.1.8** - Bug Fix (requests auto-update on collection navigation)
- [x] **v1.1.9** - Request Edit (edit name/desc/method, body format selector, headers format editor)
- [x] **v1.1.10** - Request Edit Wizard (3-step: basic info → headers → body, `>` / `<` navigation)
- [x] **v1.1.11** - File Browser & Format Conversion (navigate folders, overwrite confirm, JSON ↔ YAML)
- [x] **v1.1.12** - Edit Collection & Status Bar (edit name/desc, dynamic status bar with file path)
- [x] **v1.1.13** - Version History (snapshots on save, restore previous versions)
- [x] **v1.2** - Variables & Environments ({{var}} substitution, multiple envs, .env import)
- [ ] **v1.3** - Code Generation (Go, Python, JavaScript, TypeScript)
- [ ] **v1.4** - Testing & Automation (pre-request scripts, assertions)
- [ ] **v1.5** - Additional Protocols (GraphQL, WebSocket)
- [ ] **v1.6** - History (request/response history, diff)
- [ ] **v1.7** - Collaboration (Git sync, OpenAPI import/export)

## License

MIT License - see [LICENSE](LICENSE) for details.
