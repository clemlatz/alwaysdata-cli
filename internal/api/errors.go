package api

import "fmt"

// ErrorKind classe les erreurs pour choisir le code de sortie du programme.
type ErrorKind int

const (
	KindAPI ErrorKind = iota
	KindUsage
	KindAuth
	KindNotFound
)

// Name donne le nom utilisé dans les erreurs au format JSON.
func (k ErrorKind) Name() string {
	switch k {
	case KindUsage:
		return "usage"
	case KindAuth:
		return "auth"
	case KindNotFound:
		return "not_found"
	default:
		return "api"
	}
}

// Error est l'erreur renvoyée par le client et par les commandes.
type Error struct {
	Kind    ErrorKind
	Status  int // statut HTTP, 0 si l'erreur ne vient pas de l'API
	Message string
}

func (e *Error) Error() string { return e.Message }

// ExitCode : 1 erreur API, 2 usage, 3 authentification, 4 introuvable.
func (e *Error) ExitCode() int {
	switch e.Kind {
	case KindUsage:
		return 2
	case KindAuth:
		return 3
	case KindNotFound:
		return 4
	default:
		return 1
	}
}

func UsageErrorf(format string, args ...any) *Error {
	return &Error{Kind: KindUsage, Message: fmt.Sprintf(format, args...)}
}
