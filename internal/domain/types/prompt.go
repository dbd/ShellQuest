package types

type PromptCtx struct {
	Title       string
	Description string
	Options     []string
	Choice      int
	Boolean     bool
	Yes         bool
}

type Prompter interface {
	Prompt(*PromptCtx)
}
