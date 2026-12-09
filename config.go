package search

import (
	"net/http"
	"time"

	ierrors "github.com/cnosuke/go-gemini-grounded-search/internal/errors"
)

// ClientConfig holds the configuration for the Gemini API client.
type ClientConfig struct {
	// APIKey is the Google AI API key for authenticating requests.
	// Required unless UseVertexAI is true, in which case it is ignored.
	APIKey string

	// UseVertexAI selects the Vertex AI backend, authenticated with
	// Application Default Credentials, instead of the Gemini API with an API key.
	UseVertexAI bool

	// Project is the Google Cloud project ID. Required when UseVertexAI is true.
	Project string

	// Location is the Vertex AI location (e.g., "global", "us-central1").
	// Required when UseVertexAI is true.
	Location string

	// ModelName is the default Gemini model to be used for requests (e.g., "gemini-4-hydrogen").
	// Can be overridden per request via GenerationParams.
	ModelName string

	// DefaultTemperature is the default sampling temperature for generation.
	// Values typically range from 0.0 to 1.0. For grounded, factual responses, 0.0 is often preferred.
	// Use a pointer to distinguish between not set (nil) and explicitly set to 0.0.
	// If nil, the underlying SDK/API default will be used.
	DefaultTemperature *float32

	// DefaultMaxOutputTokens is the default maximum number of tokens to generate.
	// If nil, the underlying SDK/API default will be used.
	DefaultMaxOutputTokens *int32

	// DefaultTopK is the default TopK sampling parameter.
	// If nil, the underlying SDK/API default will be used.
	DefaultTopK *int32

	// DefaultTopP is the default TopP (nucleus) sampling parameter.
	// If nil, the underlying SDK/API default will be used.
	DefaultTopP *float32

	// DefaultSafetySettings is a list of default safety settings to apply to requests.
	// These can be overridden per request via GenerationParams.
	// If nil or empty, the underlying SDK/API defaults will apply.
	DefaultSafetySettings []*SafetySetting

	// DefaultThinkingConfig controls the Gemini model's thinking behavior.
	// If nil (default), the model's built-in thinking behavior is used as-is.
	// For Gemini 3.x and later models, use ThinkingLevel (e.g., ThinkingLevelLow).
	// For Gemini 2.5 series models, use ThinkingBudget (set to 0 to disable thinking).
	DefaultThinkingConfig *ThinkingConfig

	// HTTPClient allows providing a custom *http.Client for making API requests.
	// If nil, the underlying genai SDK will use its default HTTP client.
	HTTPClient *http.Client

	// RequestTimeout is the default timeout duration for API requests made by the client.
	// If zero, no specific timeout is set at this library's client level, relying on
	// context deadlines or underlying SDK/HTTP client timeouts.
	RequestTimeout time.Duration

	// DisableGroundingToolGlobally, if true, makes the client not automatically enable
	// the Google Search Tool, even if the method implies its use.
	// Grounding can then be explicitly enabled via GenerationParams or specific methods.
	// Given the library name, this would typically be false.
	DisableGoogleSearchToolGlobally bool

	// NoRedirection, if true, instructs the client to resolve the original URL
	// from any redirected URL returned by the grounding service.
	NoRedirection bool
}

// newDefaultClientConfig creates a ClientConfig with sensible default values.
// These defaults will be defined in constants.go.
func newDefaultClientConfig() *ClientConfig {
	defaultTemp := DefaultTemperature

	return &ClientConfig{
		ModelName:          DefaultModelName,
		DefaultTemperature: &defaultTemp,
		// DefaultMaxOutputTokens, DefaultTopK, DefaultTopP can be left nil to use SDK/API defaults
		// DefaultSafetySettings can be initialized with common safe defaults or left nil
		DefaultSafetySettings:           nil,   // Or a predefined safe default set from constants.go
		DisableGoogleSearchToolGlobally: false, // Enable grounding by default for this library
		RequestTimeout:                  DefaultRequestTimeout,
		NoRedirection:                   false, // Default to following redirects
	}
}

// validate checks that the credentials match the selected backend.
func (c *ClientConfig) validate() error {
	if !c.UseVertexAI {
		if c.APIKey == "" {
			return ErrMissingAPIKey
		}
		return nil
	}

	if c.Project == "" {
		return ierrors.Wrap(ErrMissingVertexAIConfig, "project is empty")
	}
	if c.Location == "" {
		return ierrors.Wrap(ErrMissingVertexAIConfig, "location is empty")
	}
	// The genai SDK attaches ADC only to an HTTP client it creates itself, and a custom
	// client's transport is also reused for resolving grounding URLs on arbitrary hosts.
	if c.HTTPClient != nil {
		return ierrors.Wrap(ErrUnsupportedFunctionality, "custom HTTP client cannot be used with Vertex AI")
	}
	return nil
}
