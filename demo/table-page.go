package demo

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/tabler-font"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type TablePage struct {
	app.Compo

	columns       []blazar.TableColumn[characterRow]
	rows          []characterRow
	newCharacters uint
}

type characterRow struct {
	Name   string
	Role   string
	Crew   string
	Bounty uint
}

var _ app.Initializer = (*TablePage)(nil)

func (c *TablePage) OnInit() {
	slog.DebugContext(context.TODO(), "TablePage: OnInit")

	c.columns = []blazar.TableColumn[characterRow]{
		{
			Name: "Name",
			Value: func(row characterRow) any {
				if row.Role == "Captain" {
					return app.B().
						Text(row.Name)
				}
				return row.Name
			},
		},
		{
			Name: "Role",
			Value: func(row characterRow) any {
				return row.Role
			},
		},
		{
			Name: "Crew",
			Value: func(row characterRow) any {
				return row.Crew
			},
		},
		{
			Name: "Bounty",
			Value: func(row characterRow) any {
				return row.Bounty
			},
			Type: blazar.TableColumnTypeNumber,
		},
	}
	c.rows = []characterRow{
		{
			Name:   "Monkey D. Luffy",
			Role:   "Captain",
			Crew:   "Straw Hat Pirates",
			Bounty: 3_000_000_000,
		},
		{
			Name:   "Roronoa Zoro",
			Role:   "Swordsman",
			Crew:   "Straw Hat Pirates",
			Bounty: 1_111_000_000,
		},
		{
			Name:   "Nami",
			Role:   "Navigator",
			Crew:   "Straw Hat Pirates",
			Bounty: 366_000_000,
		},
		{
			Name:   "Usopp",
			Role:   "Sniper",
			Crew:   "Straw Hat Pirates",
			Bounty: 500_000_000,
		},
		{
			Name:   "Sanji",
			Role:   "Cook",
			Crew:   "Straw Hat Pirates",
			Bounty: 1_032_000_000,
		},
		{
			Name:   "Chopper",
			Role:   "Doctor",
			Crew:   "Straw Hat Pirates",
			Bounty: 1_000,
		},
		{
			Name:   "Nico Robin",
			Role:   "Archaeologist",
			Crew:   "Straw Hat Pirates",
			Bounty: 930_000_000,
		},
		{
			Name:   "Franky",
			Role:   "Shipwright",
			Crew:   "Straw Hat Pirates",
			Bounty: 394_000_000,
		},
		{
			Name:   "Brook",
			Role:   "Musician",
			Crew:   "Straw Hat Pirates",
			Bounty: 383_000_000,
		},
		{
			Name:   "Jinbe",
			Role:   "Helmsman",
			Crew:   "Straw Hat Pirates",
			Bounty: 1_100_000_000,
		},
		{
			Name:   "Trafalgar D. Water Law",
			Role:   "Captain",
			Crew:   "Heart Pirates",
			Bounty: 3_000_000_000,
		},
		{
			Name: "Monkey D. Garp",
			Role: "Vice Admiral",
			Crew: "Navy",
		},
	}
}

func (c *TablePage) OnNav(ctx app.Context) {
	slog.DebugContext(ctx.Context, "TablePage: OnNav")
}

func (c *TablePage) Render() app.UI {
	clickFunction := func(ctx app.Context, row characterRow) {
		blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Duration(1*time.Second).Text("Clicked on "+row.Name))
	}

	removeFunction := func(ctx app.Context, row characterRow) {
		blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Duration(1*time.Second).Text("Removing "+row.Name))
		c.rows = slices.DeleteFunc(c.rows, func(r characterRow) bool {
			return r.Name == row.Name
		})
		ctx.Update()
	}

	addCharacterFrontFunction := func(ctx app.Context) {
		c.newCharacters++
		c.rows = append([]characterRow{{
			Name: fmt.Sprintf("New character %d", c.newCharacters),
			Role: fmt.Sprintf("New role %d", c.newCharacters),
			Crew: fmt.Sprintf("New crew %d", c.newCharacters),
		}}, c.rows...)

		ctx.Update()
	}

	addCharacterBackFunction := func(ctx app.Context) {
		c.newCharacters++
		c.rows = append(c.rows, characterRow{
			Name: fmt.Sprintf("New character %d", c.newCharacters),
			Role: fmt.Sprintf("New role %d", c.newCharacters),
			Crew: fmt.Sprintf("New crew %d", c.newCharacters),
		})

		ctx.Update()
	}

	removeCharactersFunction := func(ctx app.Context, rows []characterRow) {
		blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Duration(1*time.Second).Text(fmt.Sprintf("Removing %d characters", len(rows))))
		for _, row := range rows {
			c.rows = slices.DeleteFunc(c.rows, func(r characterRow) bool {
				return r.Name == row.Name
			})
		}
		ctx.Update()
	}

	return blazar.Page().
		Body(
			blazar.Snackbar().
				Observe("snackbar-message"),
			app.FieldSet().
				Body(
					app.Legend().Text("Simple"),
					blazar.Table[characterRow]().
						Interactive(false).
						Rows(c.rows).
						Columns(c.columns),
				),
			app.FieldSet().
				Body(
					app.Legend().Text("Actions"),
					app.Div().Body(
						blazar.Table[characterRow]().
							Label("One Piece Characters").
							Rows(c.rows).
							RowIDFunction(func(row characterRow) string {
								return row.Name
							}).
							Columns(c.columns).
							Action(
								blazar.TableAction{
									Name:     "Add character (front)",
									Icon:     tabler.IconOutlinePlus,
									Function: addCharacterFrontFunction,
								},
								blazar.TableAction{
									Name:     "Add character (back)",
									Icon:     tabler.IconOutlinePlus,
									Function: addCharacterBackFunction,
								},
							).
							RowAction(
								blazar.RowAction[characterRow]{
									Name:     "Click",
									Function: clickFunction,
								},
								blazar.RowAction[characterRow]{
									Name:     "",
									Icon:     tabler.IconFilledTrash,
									Color:    "red",
									Function: removeFunction,
								},
							).
							MultiRowAction(
								blazar.MultiRowAction[characterRow]{
									Name:     "Remove Selected",
									Icon:     tabler.IconFilledTrash,
									Function: removeCharactersFunction,
								},
							),
					),
				),
			app.FieldSet().
				Body(
					app.Legend().Text("Paginated"),
					blazar.Table[characterRow]().
						Label("One Piece Characters").
						PageSize(10).
						Rows(c.rows).
						RowIDFunction(func(row characterRow) string {
							return row.Name
						}).
						Columns(c.columns).
						MultiRowAction(
							blazar.MultiRowAction[characterRow]{
								Name:     "Remove Selected",
								Icon:     tabler.IconFilledTrash,
								Function: removeCharactersFunction,
							},
						),
				),
			app.FieldSet().
				Body(
					app.Legend().Text("Column Visibility"),
					blazar.Table[characterRow]().
						Label("One Piece Characters").
						PageSize(10).
						VisibleColumns([]string{"Name"}).
						Rows(c.rows).
						Columns(c.columns),
				),
		)
}
