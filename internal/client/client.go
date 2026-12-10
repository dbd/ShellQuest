package client

import (
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/area"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	pcg_area "github.com/dbd/ShellQuest/internal/domain/procedural/area"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/game"
	"github.com/dbd/ShellQuest/internal/rand"
	"github.com/dbd/ShellQuest/internal/trace"
)

type Direction int

const (
	Up Direction = iota
	Right
	Down
	Left
)

type MapFrame struct {
	Width, Height int
	ActorPos      map[types.ActorID]types.Pos
	Occupant      map[types.Pos]types.ActorID
	Area          *area.Area
}

type Frame struct {
	Actors               []ActorFrame
	ActorMap             map[types.ActorID]ActorFrame
	Map                  MapFrame
	Log                  []trace.Event
	NeedsInput           bool
	CurrentActorFrame    ActorFrame
	Round                int
	Mode                 string
	ReactionPending      bool
	TargetingPending     bool
	SpellSelectPending   bool
	TargetingOptions     []TargetItem
	SpellOptions         []SpellItem
	ReactionOptions      []types.ControllerOption
	ReactionActorID      types.ActorID
	PromptCtx            types.PromptCtx
	PromptActorID        types.ActorID
	PromptPending        bool
	FeatureSelectPending bool
	FeatureOptions       []FeatureItem
	Registry             *registry.Registry
	Debug                bool
}

type Client struct {
	playerIds map[types.ActorID]struct{}
	cmds      chan<- game.Command
	evts      <-chan game.ServerEvent

	currentActor   types.ActorID
	frame          *Frame
	options        map[types.ActorID][]types.ControllerOption
	cachedAreaSpec types.AreaGenerationSpec
	cachedArea     *area.Area

	Sink  trace.Sink
	Debug bool
}

func New(playerIDs []types.ActorID, cmds chan<- game.Command, evts <-chan game.ServerEvent, sink trace.Sink, debug bool) *Client {
	ids := make(map[types.ActorID]struct{}, len(playerIDs))
	for _, id := range playerIDs {
		ids[id] = struct{}{}
	}
	f := Frame{}
	f.Registry = registry.GlobalRegistry
	c := Client{playerIds: ids, cmds: cmds, evts: evts, Sink: sink, frame: &f, Debug: debug,
		options: make(map[types.ActorID][]types.ControllerOption)}
	c.send(game.CommandJoin{})
	return &c
}

func (c *Client) Next() *Frame {
	evt := <-c.evts
	switch e := evt.(type) {
	case game.EventSnapshot:
		return c.buildFrame(e.Snapshot)
	case game.EventPrompt:
		f := c.buildFrame(e.Snapshot)
		f.PromptPending = true
		f.PromptCtx = e.Prompt
		f.PromptActorID = e.ActorID
		return f
	case game.EventReaction:
		f := c.buildFrame(e.Snapshot)
		f.ReactionPending = true
		f.ReactionOptions = e.ReactionOptions
		f.ReactionActorID = e.ActorID
		return f
	case game.EventActions:
		c.options[e.ActorID] = e.Options
		f := c.reframe()
		c.applyOptions(f)
		return f
	}
	return c.reframe()
}

// reframe copies the current frame without its log. The UI appends each
// frame's log to what it already shows, so returning the current frame
// itself would duplicate the log.
func (c *Client) reframe() *Frame {
	f := *c.frame
	f.Log = nil
	f.Actors = slices.Clone(c.frame.Actors)
	f.ActorMap = maps.Clone(c.frame.ActorMap)
	return &f
}

// applyOptions sets each actor's options on f from the latest lists
// received.
func (c *Client) applyOptions(f *Frame) {
	if f == nil {
		return
	}
	for i, a := range f.Actors {
		a.ControllerOptions = c.options[a.id]
		f.Actors[i] = a
		if f.ActorMap != nil {
			f.ActorMap[a.id] = a
		}
		if a.id == c.currentActor {
			f.CurrentActorFrame = a
		}
	}
}

func (c *Client) SetFrame(f *Frame) {
	c.frame = f
}

func (c *Client) send(cmd game.Command) {
	c.cmds <- cmd
}

func (c *Client) sendIntent(i intent.Intent) error {
	if !c.IsPlayerTurn() && !c.frame.PromptPending {
		return fmt.Errorf("it's not your turn")
	}
	actorID := c.currentActor
	if c.frame.PromptPending {
		actorID = c.frame.PromptActorID
	}
	c.Sink.Emit(&trace.EventRaw{Name: "sent intent",
		Fields: map[string]any{"intent": i}})
	c.cmds <- game.CommandIntent{ActorID: actorID, Intent: i}
	return nil
}

// sendChoice sends a choice for the reactor when a reaction is pending,
// otherwise for the current actor's turn.
func (c *Client) sendChoice(ch types.Choice) error {
	actorID := c.currentActor
	switch {
	case c.frame.ReactionPending:
		actorID = c.frame.ReactionActorID
	case !c.IsPlayerTurn():
		return fmt.Errorf("it's not your turn")
	}
	c.Sink.Emit(&trace.EventRaw{Name: "sent choice",
		Fields: map[string]any{"choice": ch}})
	c.cmds <- game.CommandChoice{ActorID: actorID, Choice: ch}
	return nil
}

// option returns the current actor's first option of kind.
func (c *Client) option(kind types.OptionKind) (types.ControllerOption, error) {
	opt, ok := c.CurrentActorFrame().Option(kind)
	if !ok {
		return types.ControllerOption{}, fmt.Errorf("no such option this turn")
	}
	return opt, nil
}

func (c *Client) Attack(target types.ActorID) error {
	c.frame.TargetingPending = false
	c.frame.TargetingOptions = []TargetItem{}
	opt, err := c.option(types.OptionAttack)
	if err != nil {
		return err
	}
	return c.sendChoice(types.Choice{Option: opt, Targets: []types.ActorID{target}})
}

func (c *Client) Cast(opt types.ControllerOption, targets []types.ActorID, pos types.Pos, level int) error {
	c.frame.SpellSelectPending = false
	c.frame.TargetingPending = false
	c.frame.SpellOptions = []SpellItem{}
	return c.sendChoice(types.Choice{Option: opt, Targets: targets, Pos: pos, Level: level})
}

func (c *Client) EndTurn() error {
	opt, err := c.option(types.OptionEndTurn)
	if err != nil {
		return err
	}
	return c.sendChoice(types.Choice{Option: opt})
}

func (c *Client) PromptResponse(prompt types.PromptCtx) error {
	err := c.sendIntent(intent.IntentPromptResponse{Prompt: prompt})
	c.frame.PromptPending = false
	c.frame.PromptActorID = types.InvalidActorID
	return err
}

func (c *Client) Save() {
	c.send(game.CommandSave{Path: "saves/save.json"})
}

func (c *Client) Activate(opt types.ControllerOption) error {
	c.frame.FeatureSelectPending = false
	c.frame.FeatureOptions = nil
	return c.sendChoice(types.Choice{Option: opt})
}

func (c *Client) Equip(id types.ItemInstanceID) error {
	return c.sendItemChoice(types.OptionEquip, id)
}

func (c *Client) Unequip(id types.ItemInstanceID) error {
	return c.sendItemChoice(types.OptionUnequip, id)
}

// sendItemChoice sends the current actor's option of kind for item.
func (c *Client) sendItemChoice(kind types.OptionKind, item types.ItemInstanceID) error {
	for _, opt := range c.CurrentActorFrame().Options(kind) {
		if opt.Item == item {
			return c.sendChoice(types.Choice{Option: opt})
		}
	}
	return fmt.Errorf("no option for item %d", item)
}

// React answers the pending window with a reaction option, cast at slotLevel
// when it is a spell. slotLevel is zero for anything else.
func (c *Client) React(opt types.ControllerOption, slotLevel int) error {
	return c.answerReaction(types.Choice{Option: opt, Level: slotLevel})
}

// Decline answers the pending window with no reaction.
func (c *Client) Decline() error {
	return c.answerReaction(types.Choice{})
}

func (c *Client) answerReaction(ch types.Choice) error {
	if !c.frame.ReactionPending {
		return fmt.Errorf("no reaction is pending")
	}
	err := c.sendChoice(ch)
	c.frame.ReactionPending = false
	c.frame.ReactionOptions = nil
	return err
}

func (c *Client) MoveXY(dx, dy int) error {
	cpos, ok := c.frame.Map.ActorPos[c.currentActor]
	if !ok {
		return fmt.Errorf("%d is not in the area", c.currentActor)
	}
	opt, err := c.option(types.OptionMove)
	if err != nil {
		return err
	}
	return c.sendChoice(types.Choice{Option: opt, Pos: cpos.AddXY(dx, dy)})
}

func (c *Client) Move(dir Direction) error {
	switch dir {
	case Up:
		return c.MoveXY(0, -1)
	case Right:
		return c.MoveXY(1, 0)
	case Down:
		return c.MoveXY(0, 1)
	case Left:
		return c.MoveXY(-1, 0)
	}
	return nil
}

func (c *Client) IsPlayerTurn() bool {
	_, ok := c.playerIds[c.currentActor]
	return ok
}

func (c *Client) buildFrame(snap game.Snapshot) *Frame {
	f := &Frame{Registry: registry.GlobalRegistry}
	f.Debug = c.Debug
	var order []types.ActorID
	switch snap.Mode {
	case game.CombatMode:
		c.currentActor = snap.Combat.Current
		f.Round = snap.Combat.Round
		f.Mode = "Combat"
		order = snap.Combat.Order
	case game.ExplorationMode:
		c.currentActor = snap.Exploration.Current
		f.Round = 0
		f.Mode = "Exploration"
		order = snap.Exploration.Order
	}
	_, needsInput := c.playerIds[c.currentActor]
	f.NeedsInput = needsInput
	f.ActorMap = make(map[types.ActorID]ActorFrame, len(order))
	for _, id := range order {
		a, ok := snap.Actors[id]
		if !ok {
			continue
		}
		_, isLocal := c.playerIds[id]
		classes := make([]game.ClassSnapshot, len(a.Classes))
		copy(classes, a.Classes)
		inventory := make([]game.InventoryItem, len(a.Inventory))
		copy(inventory, a.Inventory)
		fa := ActorFrame{
			Name:               a.Name,
			id:                 a.ID,
			GroupKeys:          a.Groups,
			HP:                 a.HP,
			MaxHP:              a.MaxHP,
			XP:                 a.XP,
			Dead:               a.Dead,
			IsPlayerControlled: isLocal,
			Weapon:             a.Weapon,
			Armor:              a.Armor,
			PreparedSpells:     a.PreparedSpells,
			Effects:            a.Effects,
			Budget:             a.TurnBudget,
			SpellSlots:         a.SpellSlots,
			ControllerOptions:  c.options[a.ID],
			Classes:            classes,
			Inventory:          inventory,
			Stats:              a.Stats,
			Species:            a.Species,
		}
		f.ActorMap[a.ID] = fa
		if a.ID == c.currentActor {
			f.CurrentActorFrame = fa
		}
		f.Actors = append(f.Actors, fa)
	}
	w := snap.AreaSnapshot
	if !reflect.DeepEqual(w.Spec, c.cachedAreaSpec) {
		gen := pcg_area.Generator{Spec: w.Spec, Rng: rand.NewSeeded(w.Spec.Seed)}
		gw, _ := gen.Generate()
		c.cachedArea = gw.Area
		c.cachedAreaSpec = w.Spec
	}
	c.cachedArea.ActorPos = w.ActorPos
	f.Map = MapFrame{
		Width:    w.Spec.Width,
		Height:   w.Spec.Height,
		ActorPos: w.ActorPos,
		Occupant: w.Occupant,
		Area:     c.cachedArea,
	}
	f.Log = snap.LogEvents
	return f
}

func (c *Client) PlayerPos() (types.Pos, bool) {
	if _, ok := c.playerIds[c.currentActor]; !ok {
		return types.Pos{}, false
	}
	pos, ok := c.frame.Map.ActorPos[c.currentActor]
	return pos, ok
}

func (c *Client) CurrentActorFrame() ActorFrame {
	for _, pt := range c.frame.Actors {
		if pt.id == c.currentActor {
			return pt
		}
	}
	return ActorFrame{}
}
func (c *Client) ValidTargets(spec targeting.TargetSpec) []TargetItem {
	targets := []TargetItem{}
	caf := c.CurrentActorFrame()
	if caf.id == types.InvalidActorID {
		return targets
	}
	spec.Area = *c.frame.Map.Area
	for _, pt := range c.frame.Actors {
		if ok, _ := rules.CanTarget(caf, pt, spec); ok {
			dist := c.frame.Map.Area.ActorDistance(caf.id, pt.id)
			targets = append(targets, TargetItem{Name: pt.Name, ID: pt.id, Distance: dist})
		}
	}
	c.Sink.Emit(&trace.EventRaw{Name: "found targets",
		Fields: map[string]any{
			"len":         len(targets),
			"Mode":        caf.Weapon.TargetSpec.Mode,
			"RangeNormal": caf.Weapon.TargetSpec.RangeNormal,
			"RangeLong":   caf.Weapon.TargetSpec.RangeLong,
			"RequiresLOS": caf.Weapon.TargetSpec.RequiresLOS,
			"Area":        caf.Weapon.TargetSpec.Area,
			"Filter":      caf.Weapon.TargetSpec.Filter,
			"AllowDead":   caf.Weapon.TargetSpec.AllowDead,
		}})
	return targets
}

func (c *Client) ValidSpells() []SpellItem {
	spells := []SpellItem{}
	caf := c.CurrentActorFrame()
	if caf.id == types.InvalidActorID {
		return spells
	}
	for _, opt := range caf.Options(types.OptionCast) {
		if !opt.Available() {
			continue
		}
		spec, ok := registry.GlobalRegistry.Spells.Get(opt.Spell)
		if !ok {
			continue
		}
		spells = append(spells, SpellItem{Key: opt.Spell, ClassKey: opt.Class, Name: opt.Name, Option: opt, Spec: spec})
	}
	return spells
}
