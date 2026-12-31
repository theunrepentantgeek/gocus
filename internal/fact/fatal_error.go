package fact

// FatalError describes a condition that prevents a provider from producing a faithful result.
type FatalError struct {
	Provider string
	Message  string
}

// FatalErrorSource names the scanner's FatalError output. Other providers use distinct names.
const FatalErrorSource = "directoryscanner"
