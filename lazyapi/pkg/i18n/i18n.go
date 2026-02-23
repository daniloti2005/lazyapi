package i18n

// TranslationSet contains all translatable strings
type TranslationSet struct {
	// General
	AppName        string
	Version        string
	Quit           string
	Help           string
	Cancel         string
	Confirm        string
	Save           string
	Delete         string
	Edit           string
	Create         string
	Import         string
	Export         string
	Copy           string
	Paste          string
	Search         string
	Filter         string
	Clear          string
	Refresh        string
	Loading        string
	Error          string
	Success        string
	Warning        string

	// Panels
	Collections     string
	Requests        string
	Response        string
	Headers         string
	Body            string
	Auth            string
	Params          string
	Environment     string
	History         string

	// Actions
	SendRequest     string
	NewCollection   string
	NewRequest      string
	NewFolder       string
	DeleteRequest   string
	DuplicateRequest string
	CopyAsCurl      string
	ImportCollection string
	ExportCollection string

	// HTTP Methods
	MethodGET    string
	MethodPOST   string
	MethodPUT    string
	MethodPATCH  string
	MethodDELETE string
	MethodHEAD   string
	MethodOPTIONS string

	// Auth Types
	AuthNone     string
	AuthBasic    string
	AuthBearer   string
	AuthAPIKey   string
	AuthOAuth2   string
	AuthAWS      string

	// Body Types
	BodyNone       string
	BodyJSON       string
	BodyFormData   string
	BodyURLEncoded string
	BodyRaw        string
	BodyBinary     string

	// Response
	StatusCode     string
	ResponseTime   string
	ResponseSize   string
	ResponseHeaders string
	ResponseBody    string

	// Messages
	NoCollections     string
	NoRequests        string
	RequestSent       string
	RequestFailed     string
	CollectionCreated string
	CollectionDeleted string
	RequestCreated    string
	RequestDeleted    string
	RequestCopied     string
	CopiedToClipboard string

	// Prompts
	EnterCollectionName string
	EnterRequestName    string
	EnterURL            string
	ConfirmDelete       string

	// Keybindings
	KeyHelp       string
	KeyQuit       string
	KeySend       string
	KeyNewRequest string
	KeyDelete     string
	KeyEdit       string
	KeyCopy       string
	KeyNavigate   string
	KeySwitch     string
	KeySearch     string
	KeyToggle     string

	// Help Modal
	HelpTitle           string
	HelpNavigation      string
	HelpActions         string
	HelpGeneral         string
	HelpRequestEditor   string

	// File Operations (v1.1.1)
	OpenFile            string
	SaveAs              string
	CloseCollection     string
	FileOpened          string
	FileSaved           string
	CollectionClosed    string
	FileNotFound        string
	InvalidFileType     string
	NoCollectionSelected string
	UnsavedChanges      string
	DontSave            string

	// Request View (v1.1.2)
	SelectRequest       string
	PressToSend         string
	RequestCleared      string

	// History (v1.1.13)
	NoHistory           string
	Restore             string
	RestoreConfirm      string
	RestoreWarning      string
	Restored            string

	// Variables (v1.2)
	Variables           string
	Globals             string
	EnvLabel            string
	AddVariable         string
	EditVariable        string
	NoVariables         string
	ImportEnv           string
	ImportedVars        string

	// Code Generation (v1.3)
	GenerateCode        string
	SelectLanguage      string
}

// EnglishTranslationSet returns the English translations
func EnglishTranslationSet() *TranslationSet {
	return &TranslationSet{
		// General
		AppName:        "LazyAPI",
		Version:        "Version",
		Quit:           "Quit",
		Help:           "Help",
		Cancel:         "Cancel",
		Confirm:        "Confirm",
		Save:           "Save",
		Delete:         "Delete",
		Edit:           "Edit",
		Create:         "Create",
		Import:         "Import",
		Export:         "Export",
		Copy:           "Copy",
		Paste:          "Paste",
		Search:         "Search",
		Filter:         "Filter",
		Clear:          "Clear",
		Refresh:        "Refresh",
		Loading:        "Loading...",
		Error:          "Error",
		Success:        "Success",
		Warning:        "Warning",

		// Panels
		Collections:     "Collections",
		Requests:        "Requests",
		Response:        "Response",
		Headers:         "Headers",
		Body:            "Body",
		Auth:            "Auth",
		Params:          "Params",
		Environment:     "Environment",
		History:         "History",

		// Actions
		SendRequest:      "Send Request",
		NewCollection:    "New Collection",
		NewRequest:       "New Request",
		NewFolder:        "New Folder",
		DeleteRequest:    "Delete Request",
		DuplicateRequest: "Duplicate Request",
		CopyAsCurl:       "Copy as cURL",
		ImportCollection: "Import Collection",
		ExportCollection: "Export Collection",

		// HTTP Methods
		MethodGET:     "GET",
		MethodPOST:    "POST",
		MethodPUT:     "PUT",
		MethodPATCH:   "PATCH",
		MethodDELETE:  "DELETE",
		MethodHEAD:    "HEAD",
		MethodOPTIONS: "OPTIONS",

		// Auth Types
		AuthNone:   "No Auth",
		AuthBasic:  "Basic Auth",
		AuthBearer: "Bearer Token",
		AuthAPIKey: "API Key",
		AuthOAuth2: "OAuth 2.0",
		AuthAWS:    "AWS Signature",

		// Body Types
		BodyNone:       "none",
		BodyJSON:       "JSON",
		BodyFormData:   "form-data",
		BodyURLEncoded: "x-www-form-urlencoded",
		BodyRaw:        "raw",
		BodyBinary:     "binary",

		// Response
		StatusCode:      "Status",
		ResponseTime:    "Time",
		ResponseSize:    "Size",
		ResponseHeaders: "Response Headers",
		ResponseBody:    "Response Body",

		// Messages
		NoCollections:     "No collections. Press Ctrl+N to create one.",
		NoRequests:        "No requests. Press Ctrl+N to create one.",
		RequestSent:       "Request sent",
		RequestFailed:     "Request failed",
		CollectionCreated: "Collection created",
		CollectionDeleted: "Collection deleted",
		RequestCreated:    "Request created",
		RequestDeleted:    "Request deleted",
		RequestCopied:     "Request copied",
		CopiedToClipboard: "Copied to clipboard",

		// Prompts
		EnterCollectionName: "Enter collection name:",
		EnterRequestName:    "Enter request name:",
		EnterURL:            "Enter URL:",
		ConfirmDelete:       "Are you sure you want to delete this?",

		// Keybindings
		KeyHelp:       "help",
		KeyQuit:       "quit",
		KeySend:       "send",
		KeyNewRequest: "new",
		KeyDelete:     "delete",
		KeyEdit:       "edit",
		KeyCopy:       "copy",
		KeyNavigate:   "navigate",
		KeySwitch:     "switch panel",
		KeySearch:     "search",
		KeyToggle:     "toggle",

		// Help Modal
		HelpTitle:         "Keyboard Shortcuts",
		HelpNavigation:    "Navigation",
		HelpActions:       "Actions",
		HelpGeneral:       "General",
		HelpRequestEditor: "Request Editor",

		// File Operations (v1.1.1)
		OpenFile:            "Open File",
		SaveAs:              "Save As",
		CloseCollection:     "Close Collection",
		FileOpened:          "Opened",
		FileSaved:           "Saved",
		CollectionClosed:    "Collection closed",
		FileNotFound:        "File not found",
		InvalidFileType:     "Invalid file type (must be .json)",
		NoCollectionSelected: "No collection selected",
		UnsavedChanges:      "You have unsaved changes. Save before closing?",
		DontSave:            "Don't Save",

		// Request View (v1.1.2)
		SelectRequest:       "Select a request from the list or press Ctrl+N to create one",
		PressToSend:         "Press Ctrl+Enter to send request",
		RequestCleared:      "Request view cleared",

		// History (v1.1.13)
		NoHistory:           "No version history for this collection",
		Restore:             "Restore",
		RestoreConfirm:      "Restore this version?",
		RestoreWarning:      "Current changes will be replaced",
		Restored:            "Restored from",

		// Variables (v1.2)
		Variables:           "Variables",
		Globals:             "Globals",
		EnvLabel:            "Environment",
		AddVariable:         "Add Variable",
		EditVariable:        "Edit Variable",
		NoVariables:         "No variables defined",
		ImportEnv:           "Import .env",
		ImportedVars:        "Imported %d variables",

		// Code Generation (v1.3)
		GenerateCode:        "Generate Code",
		SelectLanguage:      "Select Language",
	}
}

// PortugueseTranslationSet returns the Portuguese translations
func PortugueseTranslationSet() *TranslationSet {
	return &TranslationSet{
		// General
		AppName:        "LazyAPI",
		Version:        "Versão",
		Quit:           "Sair",
		Help:           "Ajuda",
		Cancel:         "Cancelar",
		Confirm:        "Confirmar",
		Save:           "Salvar",
		Delete:         "Excluir",
		Edit:           "Editar",
		Create:         "Criar",
		Import:         "Importar",
		Export:         "Exportar",
		Copy:           "Copiar",
		Paste:          "Colar",
		Search:         "Buscar",
		Filter:         "Filtrar",
		Clear:          "Limpar",
		Refresh:        "Atualizar",
		Loading:        "Carregando...",
		Error:          "Erro",
		Success:        "Sucesso",
		Warning:        "Aviso",

		// Panels
		Collections:     "Coleções",
		Requests:        "Requisições",
		Response:        "Resposta",
		Headers:         "Cabeçalhos",
		Body:            "Corpo",
		Auth:            "Autenticação",
		Params:          "Parâmetros",
		Environment:     "Ambiente",
		History:         "Histórico",

		// Actions
		SendRequest:      "Enviar Requisição",
		NewCollection:    "Nova Coleção",
		NewRequest:       "Nova Requisição",
		NewFolder:        "Nova Pasta",
		DeleteRequest:    "Excluir Requisição",
		DuplicateRequest: "Duplicar Requisição",
		CopyAsCurl:       "Copiar como cURL",
		ImportCollection: "Importar Coleção",
		ExportCollection: "Exportar Coleção",

		// HTTP Methods
		MethodGET:     "GET",
		MethodPOST:    "POST",
		MethodPUT:     "PUT",
		MethodPATCH:   "PATCH",
		MethodDELETE:  "DELETE",
		MethodHEAD:    "HEAD",
		MethodOPTIONS: "OPTIONS",

		// Auth Types
		AuthNone:   "Sem Autenticação",
		AuthBasic:  "Basic Auth",
		AuthBearer: "Bearer Token",
		AuthAPIKey: "API Key",
		AuthOAuth2: "OAuth 2.0",
		AuthAWS:    "AWS Signature",

		// Body Types
		BodyNone:       "nenhum",
		BodyJSON:       "JSON",
		BodyFormData:   "form-data",
		BodyURLEncoded: "x-www-form-urlencoded",
		BodyRaw:        "raw",
		BodyBinary:     "binário",

		// Response
		StatusCode:      "Status",
		ResponseTime:    "Tempo",
		ResponseSize:    "Tamanho",
		ResponseHeaders: "Cabeçalhos da Resposta",
		ResponseBody:    "Corpo da Resposta",

		// Messages
		NoCollections:     "Nenhuma coleção. Pressione Ctrl+N para criar.",
		NoRequests:        "Nenhuma requisição. Pressione Ctrl+N para criar.",
		RequestSent:       "Requisição enviada",
		RequestFailed:     "Requisição falhou",
		CollectionCreated: "Coleção criada",
		CollectionDeleted: "Coleção excluída",
		RequestCreated:    "Requisição criada",
		RequestDeleted:    "Requisição excluída",
		RequestCopied:     "Requisição copiada",
		CopiedToClipboard: "Copiado para área de transferência",

		// Prompts
		EnterCollectionName: "Digite o nome da coleção:",
		EnterRequestName:    "Digite o nome da requisição:",
		EnterURL:            "Digite a URL:",
		ConfirmDelete:       "Tem certeza que deseja excluir?",

		// Keybindings
		KeyHelp:       "ajuda",
		KeyQuit:       "sair",
		KeySend:       "enviar",
		KeyNewRequest: "novo",
		KeyDelete:     "excluir",
		KeyEdit:       "editar",
		KeyCopy:       "copiar",
		KeyNavigate:   "navegar",
		KeySwitch:     "trocar painel",
		KeySearch:     "buscar",
		KeyToggle:     "alternar",

		// Help Modal
		HelpTitle:         "Atalhos de Teclado",
		HelpNavigation:    "Navegação",
		HelpActions:       "Ações",
		HelpGeneral:       "Geral",
		HelpRequestEditor: "Editor de Requisição",

		// File Operations (v1.1.1)
		OpenFile:            "Abrir Arquivo",
		SaveAs:              "Salvar Como",
		CloseCollection:     "Fechar Coleção",
		FileOpened:          "Aberto",
		FileSaved:           "Salvo",
		CollectionClosed:    "Coleção fechada",
		FileNotFound:        "Arquivo não encontrado",
		InvalidFileType:     "Tipo de arquivo inválido (deve ser .json)",
		NoCollectionSelected: "Nenhuma coleção selecionada",
		UnsavedChanges:      "Você tem alterações não salvas. Salvar antes de fechar?",
		DontSave:            "Não Salvar",

		// Request View (v1.1.2)
		SelectRequest:       "Selecione uma requisição da lista ou pressione Ctrl+N para criar",
		PressToSend:         "Pressione Ctrl+Enter para enviar requisição",
		RequestCleared:      "Visualização da requisição limpa",

		// History (v1.1.13)
		NoHistory:           "Nenhum histórico de versões para esta coleção",
		Restore:             "Restaurar",
		RestoreConfirm:      "Restaurar esta versão?",
		RestoreWarning:      "Alterações atuais serão substituídas",
		Restored:            "Restaurado de",

		// Variables (v1.2)
		Variables:           "Variáveis",
		Globals:             "Globais",
		EnvLabel:            "Ambiente",
		AddVariable:         "Adicionar Variável",
		EditVariable:        "Editar Variável",
		NoVariables:         "Nenhuma variável definida",
		ImportEnv:           "Importar .env",
		ImportedVars:        "Importadas %d variáveis",

		// Code Generation (v1.3)
		GenerateCode:        "Gerar Código",
		SelectLanguage:      "Selecionar Linguagem",
	}
}

// GetTranslationSet returns the translation set for the given language
func GetTranslationSet(lang string) *TranslationSet {
	switch lang {
	case "pt", "pt-BR", "pt-PT":
		return PortugueseTranslationSet()
	default:
		return EnglishTranslationSet()
	}
}
