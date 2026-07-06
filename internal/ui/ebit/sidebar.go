package ebit

import (
	"fmt"
	"image/color"
	"math"

	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/ui/ebit/components"
	"github.com/dbd/ShellQuest/internal/ui/ebit/sprite"
	euimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
)

type sidebarPanel struct {
	name             *widget.Label
	classContainer   *widget.Container
	statStr, statDex *components.SpriteTextWidget
	statCon, statInt *components.SpriteTextWidget
	statWis, statCha *components.SpriteTextWidget
	hp               *widget.Label
	weapon           *widget.Label
	mode             *widget.Label
	round            *widget.Label
	actorContainer   *widget.Container
}

// newSidebarPanel builds the sidebar's widget tree: name, a per-frame-rebuilt
// class list, a divider, the STR/DEX/CON/INT/WIS/CHA stat rows, HP/weapon,
// mode/round, and a per-frame-rebuilt actor list. Returned sidebarPanel holds
// references to every mutable widget so updateSidebarPanel can refresh them
// without rebuilding the tree each frame.
func newSidebarPanel(ctx RenderCtx) (*widget.Container, sidebarPanel) {
	face, scale := ctx.face, ctx.scale
	cs := int(math.Round(float64(sprite.DefaultBorder.TopLeft.H) * scale))
	pad := cs + int(math.Round(4*scale))

	root := components.NewPanel(ctx.panelNS, widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionVertical),
		widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(pad)),
		widget.RowLayoutOpts.Spacing(0),
	))

	name := components.NewLabel("Loading...", face, colorLightGrey, widget.LabelOpts.TextOpts(widget.TextOpts.WidgetOpts(components.Stretch)))
	classContainer := components.NewVerticalContainer(widget.ContainerOpts.WidgetOpts(components.Stretch))

	divider := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(euimage.NewNineSliceColor(color.RGBA{218, 200, 182, 255})),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(0, int(math.Round(2*scale))),
			components.Stretch,
		),
	)

	statsSheet := ctx.stats
	statStr := components.NewSpriteTextWidget(statsSheet, sprite.Stats.Str, face, scale)
	statDex := components.NewSpriteTextWidget(statsSheet, sprite.Stats.Dex, face, scale)
	statCon := components.NewSpriteTextWidget(statsSheet, sprite.Stats.Con, face, scale)
	statInt := components.NewSpriteTextWidget(statsSheet, sprite.Stats.Int, face, scale)
	statWis := components.NewSpriteTextWidget(statsSheet, sprite.Stats.Wis, face, scale)
	statCha := components.NewSpriteTextWidget(statsSheet, sprite.Stats.Cha, face, scale)
	for _, s := range []*components.SpriteTextWidget{statStr, statDex, statCon, statInt, statWis, statCha} {
		s.Color = colorBackground
	}

	strDexRow := components.NewHorizontalContainer(widget.ContainerOpts.WidgetOpts(components.Stretch))
	strDexRow.AddChild(statStr, statDex)
	conIntRow := components.NewHorizontalContainer(widget.ContainerOpts.WidgetOpts(components.Stretch))
	conIntRow.AddChild(statCon, statInt)
	wisChaRow := components.NewHorizontalContainer(widget.ContainerOpts.WidgetOpts(components.Stretch))
	wisChaRow.AddChild(statWis, statCha)

	hp := components.NewLabel("", face, colorBackground, widget.LabelOpts.TextOpts(widget.TextOpts.WidgetOpts(components.Stretch)))
	weapon := components.NewLabel("", face, colorBackground, widget.LabelOpts.TextOpts(widget.TextOpts.WidgetOpts(components.Stretch)))
	mode := components.NewLabel("", face, colorBackground, widget.LabelOpts.TextOpts(widget.TextOpts.WidgetOpts(components.Stretch)))
	round := components.NewLabel("", face, colorBackground, widget.LabelOpts.TextOpts(widget.TextOpts.WidgetOpts(components.Stretch)))
	actorContainer := components.NewVerticalContainer(widget.ContainerOpts.WidgetOpts(components.Stretch))

	root.AddChild(
		name,
		classContainer,
		divider,
		strDexRow,
		conIntRow,
		wisChaRow,
		hp,
		weapon,
		mode,
		round,
		actorContainer,
	)

	return root, sidebarPanel{
		name:           name,
		classContainer: classContainer,
		statStr:        statStr,
		statDex:        statDex,
		statCon:        statCon,
		statInt:        statInt,
		statWis:        statWis,
		statCha:        statCha,
		hp:             hp,
		weapon:         weapon,
		mode:           mode,
		round:          round,
		actorContainer: actorContainer,
	}
}

// updateSidebarPanel refreshes every mutable widget in ctx.sidebarPanel from
// ctx.frame, without rebuilding the static parts of the tree. classContainer
// and actorContainer are rebuilt each call since their child count varies
// with the data.
func updateSidebarPanel(ctx RenderCtx) {
	sp := &ctx.sidebarPanel
	frame, face := ctx.frame, ctx.face
	var player client.ActorFrame
	for _, a := range frame.Actors {
		if a.IsPlayerControlled {
			player = a
			break
		}
	}

	sp.name.Label = player.Name

	sp.classContainer.RemoveChildren()
	for _, c := range player.Classes {
		sp.classContainer.AddChild(components.NewLabel(
			fmt.Sprintf("  %s %d", c.Name, c.Level), face, colorBackground,
			widget.LabelOpts.TextOpts(widget.TextOpts.WidgetOpts(components.Stretch)),
		))
	}

	sp.statStr.Text = fmt.Sprintf("STR %d", player.Stats.Str)
	sp.statDex.Text = fmt.Sprintf("DEX %d", player.Stats.Dex)
	sp.statCon.Text = fmt.Sprintf("CON %d", player.Stats.Con)
	sp.statInt.Text = fmt.Sprintf("INT %d", player.Stats.Int)
	sp.statWis.Text = fmt.Sprintf("WIS %d", player.Stats.Wis)
	sp.statCha.Text = fmt.Sprintf("CHA %d", player.Stats.Cha)

	sp.hp.Label = fmt.Sprintf("HP: %d/%d", player.HP, player.MaxHP)
	sp.weapon.Label = ""
	if player.Weapon.Name != "" {
		sp.weapon.Label = fmt.Sprintf("Weapon: %s", player.Weapon.Name)
	}

	sp.mode.Label = fmt.Sprintf("Mode:  %s", frame.Mode)
	sp.round.Label = fmt.Sprintf("Round: %d", frame.Round)

	sp.actorContainer.RemoveChildren()
	for _, a := range frame.Actors {
		clr := hpColor(a.HP, a.MaxHP)
		prefix := "  "
		if a.ID() == frame.CurrentActorFrame.ID() {
			prefix = "> "
			clr = colorCyan
		}
		sp.actorContainer.AddChild(components.NewLabel(
			fmt.Sprintf("%s%s %d/%d", prefix, a.Name, a.HP, a.MaxHP), face, clr,
			widget.LabelOpts.TextOpts(widget.TextOpts.WidgetOpts(components.Stretch)),
		))
	}
}
