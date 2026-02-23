package codegen

import (
	"github.com/lazyapi/lazyapi/pkg/collections"
)

// Language represents a programming language for code generation
type Language string

const (
	LangGo         Language = "go"
	LangPython     Language = "python"
	LangJavaScript Language = "javascript"
	LangTypeScript Language = "typescript"
	LangRust       Language = "rust"
)

// LanguageInfo contains display information for a language
type LanguageInfo struct {
	Name      string
	Extension string
	Library   string
}

// GetLanguageInfo returns display info for a language
func GetLanguageInfo(lang Language) LanguageInfo {
	switch lang {
	case LangGo:
		return LanguageInfo{Name: "Go", Extension: ".go", Library: "net/http"}
	case LangPython:
		return LanguageInfo{Name: "Python", Extension: ".py", Library: "requests"}
	case LangJavaScript:
		return LanguageInfo{Name: "JavaScript", Extension: ".js", Library: "fetch"}
	case LangTypeScript:
		return LanguageInfo{Name: "TypeScript", Extension: ".ts", Library: "fetch"}
	case LangRust:
		return LanguageInfo{Name: "Rust", Extension: ".rs", Library: "reqwest"}
	default:
		return LanguageInfo{Name: "Unknown", Extension: ".txt", Library: ""}
	}
}

// GetAllLanguages returns all available languages
func GetAllLanguages() []Language {
	return []Language{LangGo, LangPython, LangJavaScript, LangTypeScript, LangRust}
}

// CodeGenerator interface for generating code from requests
type CodeGenerator interface {
	Generate(req *collections.Request) string
	Language() Language
}

// GenerateCode generates code for the given language
func GenerateCode(req *collections.Request, lang Language) string {
	var gen CodeGenerator
	switch lang {
	case LangGo:
		gen = &GoGenerator{}
	case LangPython:
		gen = &PythonGenerator{}
	case LangJavaScript:
		gen = &JavaScriptGenerator{}
	case LangTypeScript:
		gen = &TypeScriptGenerator{}
	case LangRust:
		gen = &RustGenerator{}
	default:
		return "// Unsupported language"
	}
	return gen.Generate(req)
}
