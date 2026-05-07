package testutil

import "github.com/dbd/ShellQuest/internal/domain/types"

type Prompter struct {
	Choice int
	Yes    bool
}

func NewPrompter() *Prompter { return &Prompter{} }

func (p *Prompter) WithChoice(i int) *Prompter {
	p.Choice = i
	return p
}

func (p *Prompter) WithYes(y bool) *Prompter {
	p.Yes = y
	return p
}

func (p *Prompter) Prompt(prompt *types.PromptCtx) {
	prompt.Choice = p.Choice
	prompt.Yes = p.Yes
}
