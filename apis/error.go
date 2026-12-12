package apis

import (
	"fmt"
	"net/http"

	"github.com/nanoteck137/pyrin"
)

const (
	ErrTypeInvalidAuth   = pyrin.ErrorType("INVALID_AUTH")
	ErrTypeNotAuthorized = pyrin.ErrorType("NOT_AUTHORIZED")
	ErrTypeInvalidParam  = pyrin.ErrorType("INVALID_PARAM")
	ErrTypeInvalidQuery  = pyrin.ErrorType("INVALID_QUERY")
	ErrTypeInvalidSort   = pyrin.ErrorType("INVALID_SORT")

	ErrTypeUserNotFound     = pyrin.ErrorType("USER_NOT_FOUND")
	ErrTypeApiTokenNotFound = pyrin.ErrorType("API_TOKEN_NOT_FOUND")

	ErrTypeChallengeMismatch = pyrin.ErrorType("CHALLENGE_MISMATCH")
	ErrTypeProviderNotFound  = pyrin.ErrorType("PROVIDER_NOT_FOUND")
	ErrTypeRequestNotFound   = pyrin.ErrorType("REQUEST_NOT_FOUND")

	ErrTypeProjectNotFound   = pyrin.ErrorType("PROJECT_NOT_FOUND")
	ErrTypeProjectSlugExists = pyrin.ErrorType("PROJECT_SLUG_EXISTS")
	ErrTypeProjectInvalid    = pyrin.ErrorType("PROJECT_INVALID")

	ErrTypeRegistryNotFound      = pyrin.ErrorType("REGISTRY_NOT_FOUND")
	ErrTypeRegistryAlreadyExists = pyrin.ErrorType("REGISTRY_ALREADY_EXISTS")
	ErrTypeRegistryInUse         = pyrin.ErrorType("REGISTRY_IN_USE")
	ErrTypeRegistryInvalid       = pyrin.ErrorType("REGISTRY_INVALID")

	ErrTypeForgejoUnavailable = pyrin.ErrorType("FORGEJO_UNAVAILABLE")
	ErrTypeForgejoError       = pyrin.ErrorType("FORGEJO_ERROR")

	ErrTypeBuildNotFound      = pyrin.ErrorType("BUILD_NOT_FOUND")
	ErrTypeBuildInvalidRef    = pyrin.ErrorType("BUILD_INVALID_REF")
	ErrTypeBuildAlreadyActive = pyrin.ErrorType("BUILD_ALREADY_ACTIVE")

	ErrTypeWebhookTargetNotFound = pyrin.ErrorType("WEBHOOK_TARGET_NOT_FOUND")
	ErrTypeWebhookTargetInUse    = pyrin.ErrorType("WEBHOOK_TARGET_IN_USE")
	ErrTypeWebhookTargetInvalid  = pyrin.ErrorType("WEBHOOK_TARGET_INVALID")
)

func InvalidAuth(message string) *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusUnauthorized,
		Type:    ErrTypeInvalidAuth,
		Message: "Invalid auth: " + message,
	}
}

func NotAuthorized() *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusForbidden,
		Type:    ErrTypeNotAuthorized,
		Message: "Not authorized",
	}
}

func InvalidParam(name string) *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusBadRequest,
		Type:    ErrTypeInvalidParam,
		Message: fmt.Sprintf("invalid param: %s", name),
	}
}

func InvalidSort(err error) *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusBadRequest,
		Type:    ErrTypeInvalidSort,
		Message: "Invalid sort",
		Extra: map[string]any{
			"sort": err.Error(),
		},
	}
}

func QueryError(filterErr, sortErr error) *pyrin.Error {
	extra := map[string]any{}
	if filterErr != nil {
		extra["filter"] = filterErr.Error()
	}

	if sortErr != nil {
		extra["sort"] = sortErr.Error()
	}

	return &pyrin.Error{
		Code:    http.StatusBadRequest,
		Type:    ErrTypeInvalidQuery,
		Message: "Invalid query",
		Extra:   extra,
	}
}

func UserNotFound() *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusNotFound,
		Type:    ErrTypeUserNotFound,
		Message: "User not found",
	}
}

func ApiTokenNotFound() *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusNotFound,
		Type:    ErrTypeApiTokenNotFound,
		Message: "API token not found",
	}
}

func ChallengeMismatch() *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusBadRequest,
		Type:    ErrTypeChallengeMismatch,
		Message: "Challenge mismatch",
	}
}

func ProviderNotFound() *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusNotFound,
		Type:    ErrTypeProviderNotFound,
		Message: "Provider not found",
	}
}

func RequestNotFound() *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusNotFound,
		Type:    ErrTypeRequestNotFound,
		Message: "Request not found",
	}
}

func ProjectNotFound() *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusNotFound,
		Type:    ErrTypeProjectNotFound,
		Message: "Project not found",
	}
}

func ProjectSlugExists() *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusConflict,
		Type:    ErrTypeProjectSlugExists,
		Message: "A project with this slug already exists",
	}
}

func ProjectInvalid(message string) *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusBadRequest,
		Type:    ErrTypeProjectInvalid,
		Message: message,
	}
}

func ForgejoUnavailable(message string) *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusServiceUnavailable,
		Type:    ErrTypeForgejoUnavailable,
		Message: message,
	}
}

func ForgejoError(err error) *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusBadGateway,
		Type:    ErrTypeForgejoError,
		Message: "Forgejo request failed: " + err.Error(),
	}
}

func BuildNotFound() *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusNotFound,
		Type:    ErrTypeBuildNotFound,
		Message: "Build not found",
	}
}

func BuildInvalidRef() *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusBadRequest,
		Type:    ErrTypeBuildInvalidRef,
		Message: "Invalid build ref",
	}
}

func BuildAlreadyActive() *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusConflict,
		Type:    ErrTypeBuildAlreadyActive,
		Message: "A build for this ref is already queued or running",
	}
}

func RegistryNotFound() *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusNotFound,
		Type:    ErrTypeRegistryNotFound,
		Message: "Registry not found",
	}
}

func RegistryAlreadyExists() *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusConflict,
		Type:    ErrTypeRegistryAlreadyExists,
		Message: "A registry with this name or base path already exists",
	}
}

func RegistryInUse() *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusConflict,
		Type:    ErrTypeRegistryInUse,
		Message: "Registry is in use by projects",
	}
}

func RegistryInvalid(message string) *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusBadRequest,
		Type:    ErrTypeRegistryInvalid,
		Message: message,
	}
}

func WebhookTargetNotFound() *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusNotFound,
		Type:    ErrTypeWebhookTargetNotFound,
		Message: "Webhook target not found",
	}
}

func WebhookTargetInUse() *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusConflict,
		Type:    ErrTypeWebhookTargetInUse,
		Message: "Webhook target is in use by projects",
	}
}

func WebhookTargetInvalid(message string) *pyrin.Error {
	return &pyrin.Error{
		Code:    http.StatusBadRequest,
		Type:    ErrTypeWebhookTargetInvalid,
		Message: message,
	}
}
