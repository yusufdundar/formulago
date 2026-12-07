/*
Copyright © 2022 Yusuf DÜNDAR <info@dundar.dev>
*/
package cmd

import (
	"fmt"
	"time"

	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
	"github.com/yusufdundar/formulago/parser"
)

const DATE_FORMAT_STRING = "02.01.2006 15:04:05"

var Driver bool
var Constructor bool
var Race bool

// resultCmd represents the result command
var resultCmd = &cobra.Command{
	Use:   "result",
	Short: "Displays the standings of drivers or constructors and race result",
	Long: `This command displays current statistics about F1 races 
	such as driver, constructor or race in your terminal.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		switch {
		case Driver:
			return showDriver(cmd)
		case Constructor:
			return showConstructor(cmd)
		case Race:
			return showRace(cmd)
		default:
			return cmd.Help()
		}
	},
}

func showDriver(cmd *cobra.Command) error {
	captionText := "\nCurrent Driver standings as of " + time.Now().Format(DATE_FORMAT_STRING)
	driverData, err := parser.DriverStandings()
	if err != nil {
		return err
	}
	if len(driverData) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "No driver standings published for this season.")
		return nil
	}
	fmt.Fprintln(cmd.OutOrStdout(), captionText)

	// Prepare data for table
	var data [][]string
	for _, driver := range driverData {
		data = append(data, []string{driver.Pos, driver.Name, driver.Nat, driver.Team, driver.Pts})
	}

	// Create and render table
	table := tablewriter.NewWriter(cmd.OutOrStdout())
	table.SetHeader([]string{"POS", "DRIVER", "NATION", "TEAM", "PTS"})
	table.AppendBulk(data)
	table.Render()
	return nil
}

func showConstructor(cmd *cobra.Command) error {
	captionText := "\nCurrent constructor standings as of " + time.Now().Format(DATE_FORMAT_STRING)
	teamData, err := parser.TeamStandings()
	if err != nil {
		return err
	}
	if len(teamData) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "No constructor standings published for this season.")
		return nil
	}
	fmt.Fprintln(cmd.OutOrStdout(), captionText)

	// Prepare data for table
	var data [][]string
	for _, team := range teamData {
		data = append(data, []string{team.Pos, team.Name, team.Pts})
	}

	// Create and render table
	table := tablewriter.NewWriter(cmd.OutOrStdout())
	table.SetHeader([]string{"POS", "TEAM", "PTS"})
	table.AppendBulk(data)
	table.Render()
	return nil
}

func showRace(cmd *cobra.Command) error {
	captionText := "\nRace results as of " + time.Now().Format(DATE_FORMAT_STRING)
	raceData, err := parser.RaceResults()
	if err != nil {
		return err
	}
	if len(raceData) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "No race results published for this season.")
		return nil
	}
	fmt.Fprintln(cmd.OutOrStdout(), captionText)

	// Prepare data for table
	var data [][]string
	for _, race := range raceData {
		data = append(data, []string{race.GrandPrix, race.Date, race.Winner, race.Car, race.Laps, race.Time})
	}

	// Create and render table
	table := tablewriter.NewWriter(cmd.OutOrStdout())
	table.SetHeader([]string{"GRAND PRIX", "DATE", "WINNER", "CAR", "LAPS", "TIME"})
	table.AppendBulk(data)
	table.Render()
	return nil
}

func init() {
	rootCmd.AddCommand(resultCmd)

	resultCmd.Flags().BoolVarP(&Driver, "driver", "d", false, "Display driver standings")
	resultCmd.Flags().BoolVarP(&Constructor, "constructor", "c", false, "Display constructor standings")
	resultCmd.Flags().BoolVarP(&Race, "race", "r", false, "Display race results")

}
