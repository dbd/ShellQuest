package types

type Tool string

const (
	// Artisan's Tools
	ToolAlchemistSupplies    Tool = "tag.tool.alchemist_supplies"
	ToolBrewerSupplies       Tool = "tag.tool.brewer_supplies"
	ToolCalligrapherSupplies Tool = "tag.tool.calligrapher_supplies"
	ToolCarpenterTools       Tool = "tag.tool.carpenter_tools"
	ToolCartographerTools    Tool = "tag.tool.cartographer_tools"
	ToolCobblerTools         Tool = "tag.tool.cobbler_tools"
	ToolCookUtensils         Tool = "tag.tool.cook_utensils"
	ToolGlassblowerTools     Tool = "tag.tool.glassblower_tools"
	ToolJewelerTools         Tool = "tag.tool.jeweler_tools"
	ToolLeatherworkerTools   Tool = "tag.tool.leatherworker_tools"
	ToolMasonTools           Tool = "tag.tool.mason_tools"
	ToolPainterSupplies      Tool = "tag.tool.painter_supplies"
	ToolPotterTools          Tool = "tag.tool.potter_tools"
	ToolSmithTools           Tool = "tag.tool.smith_tools"
	ToolTinkerTools          Tool = "tag.tool.tinker_tools"
	ToolWeaverTools          Tool = "tag.tool.weaver_tools"
	ToolWoodcarverTools      Tool = "tag.tool.woodcarver_tools"

	// Other Tools
	ToolDisguiseKit    Tool = "tag.tool.disguise_kit"
	ToolForgeryKit     Tool = "tag.tool.forgery_kit"
	ToolHerbalismKit   Tool = "tag.tool.herbalism_kit"
	ToolNavigatorTools Tool = "tag.tool.navigator_tools"
	ToolPoisonerKit    Tool = "tag.tool.poisoner_kit"
	ToolThievesTools   Tool = "tag.tool.thieves_tools"

	// Gaming Sets
	ToolDiceSet            Tool = "tag.tool.dice_set"
	ToolDragonchessSet     Tool = "tag.tool.dragonchess_set"
	ToolPlayingCardSet     Tool = "tag.tool.playing_card_set"
	ToolThreeDragonAnteSet Tool = "tag.tool.three_dragon_ante_set"

	// Musical Instruments
	ToolBagpipes Tool = "tag.tool.bagpipes"
	ToolDrum     Tool = "tag.tool.drum"
	ToolDulcimer Tool = "tag.tool.dulcimer"
	ToolFlute    Tool = "tag.tool.flute"
	ToolHorn     Tool = "tag.tool.horn"
	ToolLute     Tool = "tag.tool.lute"
	ToolLyre     Tool = "tag.tool.lyre"
	ToolPanFlute Tool = "tag.tool.pan_flute"
	ToolShawm    Tool = "tag.tool.shawm"
	ToolViol     Tool = "tag.tool.viol"
)

func (t Tool) String() string {
	return string(t)
}
