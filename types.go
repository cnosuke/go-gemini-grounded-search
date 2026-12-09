package search

import (
	"google.golang.org/genai"
)

// --- Harm Categories and Block Thresholds ---

// HarmCategory defines the type of harmful content for your application.
// These string constants should align with your expected JSON representation.
// Note: When creating genai.SafetySetting for the SDK, these string values
// will need to be mapped to the SDK's genai.HarmCategory (enum/int type).
type HarmCategory string

// Constants for HarmCategory (application-level)
const (
	HarmCategoryHarassment       HarmCategory = "HARM_CATEGORY_HARASSMENT"
	HarmCategoryHateSpeech       HarmCategory = "HARM_CATEGORY_HATE_SPEECH"
	HarmCategorySexuallyExplicit HarmCategory = "HARM_CATEGORY_SEXUALLY_EXPLICIT"
	HarmCategoryDangerousContent HarmCategory = "HARM_CATEGORY_DANGEROUS_CONTENT"
	HarmCategoryUnspecified      HarmCategory = "HARM_CATEGORY_UNSPECIFIED" // Note: Verify how the SDK's genai.HarmCategory handles unspecified or default cases.
)

// HarmBlockThreshold defines the threshold for blocking harmful content for your application.
// These string constants should align with your expected JSON representation.
// Note: When creating genai.SafetySetting for the SDK, these string values
// will need to be mapped to the SDK's genai.HarmBlockThreshold (enum/int type).
type HarmBlockThreshold string

// Constants for HarmBlockThreshold (application-level)
const (
	HarmBlockThresholdUnspecified   HarmBlockThreshold = "HARM_BLOCK_THRESHOLD_UNSPECIFIED" // Note: Verify how the SDK's genai.HarmBlockThreshold handles unspecified or default.
	HarmBlockThresholdBlockLow      HarmBlockThreshold = "BLOCK_LOW_AND_ABOVE"
	HarmBlockThresholdBlockMedium   HarmBlockThreshold = "BLOCK_MEDIUM_AND_ABOVE"
	HarmBlockThresholdBlockOnlyHigh HarmBlockThreshold = "BLOCK_ONLY_HIGH"
	HarmBlockThresholdBlockNone     HarmBlockThreshold = "BLOCK_NONE"
)

// SafetySetting configures the blocking of harmful content for a specific category.
// This uses your application-level string types. Conversion to SDK types is needed before API calls.
type SafetySetting struct {
	Category  HarmCategory       `json:"category"`
	Threshold HarmBlockThreshold `json:"threshold"`
}

// ThinkingLevel controls the level of thinking the model should perform.
// Recommended for Gemini 3.x and later models. Gemini 4 models do not support ThinkingLevelMinimal.
type ThinkingLevel string

// Constants for ThinkingLevel
const (
	ThinkingLevelUnspecified ThinkingLevel = "THINKING_LEVEL_UNSPECIFIED"
	ThinkingLevelLow         ThinkingLevel = "LOW"
	ThinkingLevelMedium      ThinkingLevel = "MEDIUM"
	ThinkingLevelHigh        ThinkingLevel = "HIGH"
	ThinkingLevelMinimal     ThinkingLevel = "MINIMAL"
)

// ThinkingConfig controls the Gemini model's thinking behavior.
//
// For Gemini 3.x and later models (e.g., gemini-4-hydrogen, gemini-4-neon),
// use ThinkingLevel (ThinkingLevelMinimal, ThinkingLevelLow, ThinkingLevelMedium, ThinkingLevelHigh).
// Gemini 4 models do not support ThinkingLevelMinimal.
// For Gemini 2.5 series models, use ThinkingBudget (numeric token count).
// When this config is nil (the default), the model's built-in thinking behavior is used as-is.
type ThinkingConfig struct {
	// IncludeThoughts indicates whether to include thoughts in the response.
	// If true, thoughts are returned only if the model supports it and thoughts are available.
	IncludeThoughts bool `json:"include_thoughts,omitempty"`
	// ThinkingBudget indicates the thinking budget in tokens.
	// Set to 0 to disable thinking. If nil, the model's default budget is used.
	// Recommended for Gemini 2.5 series models.
	ThinkingBudget *int32 `json:"thinking_budget,omitempty"`
	// ThinkingLevel controls the level of thinking the model should perform.
	// Recommended for Gemini 3.x and later models.
	ThinkingLevel ThinkingLevel `json:"thinking_level,omitempty"`
}

func (tc *ThinkingConfig) toSDK() *genai.ThinkingConfig {
	if tc == nil {
		return nil
	}
	sdkConfig := &genai.ThinkingConfig{
		IncludeThoughts: tc.IncludeThoughts,
	}
	if tc.ThinkingBudget != nil {
		budget := *tc.ThinkingBudget
		sdkConfig.ThinkingBudget = &budget
	}
	if tc.ThinkingLevel != "" {
		sdkConfig.ThinkingLevel = genai.ThinkingLevel(tc.ThinkingLevel)
	}
	return sdkConfig
}

// --- Grounding and Response Types ---

// GroundingAttribution represents a source that the Gemini model used
// to ground its generated content. This is a custom structure for your application.
type GroundingAttribution struct {
	// Title of the web page or document from which the content was sourced.
	Title string `json:"title,omitempty"`

	// Domain of the source
	Domain string `json:"domain,omitempty"`

	// URL of the sourc
	URL string `json:"url,omitempty"`

	// Segments contains the text segment that was generated.
	Segments []GroundingAttributionSegment `json:"segments,omitempty"`
}

// GroundingAttributionSegment represents a text segment within a grounding attribution.
type GroundingAttributionSegment struct {
	// StartIndex is the starting index of the segment in the generated text.
	StartIndex int `json:"start_index,omitempty"`

	// PartIndex is the index of the part in the generated text.
	PartIndex int `json:"part_index,omitempty"`

	// EndIndex is the ending index of the segment in the generated text.
	EndIndex int `json:"end_index,omitempty"`

	// Text is the actual text segment that was generated.
	Text string `json:"text,omitempty"`

	// ConfidenceScore is the model's confidence score for this segment.
	ConfidenceScore float32 `json:"confidence_score,omitempty"`
}

// Response is the structured output returned by methods like GenerateGroundedContent.
// It contains the text generated by the model and any grounding information.
type Response struct {
	// GeneratedText is the primary textual content generated by the Gemini model.
	GeneratedText string `json:"generated_text"`

	// GroundingAttributions lists the sources that the model cited.
	// These will be constructed by your application from the genai.GroundingMetadata
	GroundingAttributions []GroundingAttribution `json:"grounding_attributions,omitempty"`

	// SearchSuggestions contains a list of related search queries, if provided by the API or model.
	// Note: Verify if and how the new genai SDK provides search suggestions. This field might need adjustment or removal.
	SearchSuggestions []string `json:"search_suggestions,omitempty"`

	// PromptFeedback contains feedback regarding the safety ratings of the input prompt.
	// This field will be populated from the new SDK's genai.PromptFeedback.
	PromptFeedback *genai.GenerateContentResponsePromptFeedback `json:"prompt_feedback,omitempty"`

	// Candidates gives access to all generated candidates from the model,
	// including safety ratings and other metadata. Typically, GeneratedText
	// is derived from the first candidate.
	// This field is not marshalled to JSON by default.
	// This field will be populated from the new SDK's []*genai.Candidate.
	Candidates []*genai.Candidate `json:"-"`

	// RawResponse holds the original response from the genai SDK for advanced use cases.
	// This field is not marshalled to JSON by default.
	// This field will be populated from the new SDK's *genai.GenerateContentResponse.
	RawResponse *genai.GenerateContentResponse `json:"-"`
}

// --- Request Parameter Types ---

// GenerationParams defines the parameters for a grounded content generation request.
// These parameters will generally be mapped to the new SDK's genai.GenerationConfig struct.
type GenerationParams struct {
	// Prompt is the input text or query for the model.
	Prompt string `json:"prompt"`

	// ModelName specifies the Gemini model to use for the request.
	// If empty, a default model specified at the client level will be used.
	ModelName string `json:"model_name,omitempty"` // This is usually part of the model client, not GenerationConfig.

	// Temperature controls the randomness of the output. Values typically range from 0.0 to 2.0.
	// Corresponds to genai.GenerationConfig.Temperature.
	Temperature *float32 `json:"temperature,omitempty"`

	// MaxOutputTokens sets the maximum number of tokens to generate in the response.
	// Corresponds to genai.GenerationConfig.MaxOutputTokens.
	MaxOutputTokens *int32 `json:"max_output_tokens,omitempty"`

	// TopK reduces the set of tokens to consider to the K most probable tokens at each step.
	// Corresponds to genai.GenerationConfig.TopK.
	TopK *int32 `json:"top_k,omitempty"`

	// TopP uses nucleus sampling, considering the smallest set of tokens whose cumulative probability exceeds P.
	// Corresponds to genai.GenerationConfig.TopP.
	TopP *float32 `json:"top_p,omitempty"`

	// CandidateCount is the number of generated response messages to return.
	// For Gemini API's non-streaming GenerateContent, this is typically 1.
	// Corresponds to genai.GenerationConfig.CandidateCount.
	CandidateCount *int32 `json:"candidate_count,omitempty"`

	// StopSequences is a list of sequences that will cause the model to stop generating.
	// Corresponds to genai.GenerationConfig.StopSequences (which is []string).
	StopSequences []string `json:"stop_sequences,omitempty"`

	// SafetySettings is a list of safety settings to apply to the request, overriding client defaults.
	// Note: These []*SafetySetting (application-level) will need to be converted to
	// []*genai.SafetySetting (SDK-level, using SDK enum types for Category and Threshold)
	// before being used in genai.GenerationConfig.SafetySettings.
	SafetySettings []*SafetySetting `json:"safety_settings,omitempty"`

	// ThinkingConfig overrides the client-level thinking configuration for this request.
	ThinkingConfig *ThinkingConfig `json:"thinking_config,omitempty"`
}
