package grouping_test

import (
	"slices"
	"testing"
	"time"

	"github.com/eaardal/photogrouper/internal/grouping"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func moveTakenOn(name string, taken time.Time) grouping.Move {
	return grouping.Move{
		SourcePath: "/photos/" + name,
		DestPath:   "/photos/" + taken.Format(grouping.DateFolderLayout) + "/" + name,
		TakenAt:    taken,
	}
}

func TestFolders_GroupsMovesByDestinationFolder(t *testing.T) {
	day := time.Date(2024, time.March, 21, 0, 0, 0, 0, time.Local)
	plan := grouping.Plan{Moves: []grouping.Move{
		moveTakenOn("a.jpg", day.Add(8*time.Hour)),
		moveTakenOn("b.jpg", day.Add(20*time.Hour)),
	}}

	folders := plan.Folders()

	require.Len(t, folders, 1)
	assert.Equal(t, "2024.03.21", folders[0].Name)
	assert.Len(t, folders[0].Moves, 2)
}

func TestFolders_OrdersFoldersOldestFirst(t *testing.T) {
	plan := grouping.Plan{Moves: []grouping.Move{
		moveTakenOn("later.jpg", time.Date(2025, time.January, 5, 12, 0, 0, 0, time.Local)),
		moveTakenOn("earlier.jpg", time.Date(2024, time.March, 21, 12, 0, 0, 0, time.Local)),
	}}

	folders := plan.Folders()

	require.Len(t, folders, 2)
	assert.Equal(t, "2024.03.21", folders[0].Name)
	assert.Equal(t, "2025.01.05", folders[1].Name)
}

func TestFolders_NamesSortIntoDateOrderOnTheirOwn(t *testing.T) {
	// The whole point of yyyy.mm.dd: Finder, ls and anything else that sorts by
	// name lands on the same order as sorting by date.
	plan := grouping.Plan{Moves: []grouping.Move{
		moveTakenOn("a.jpg", time.Date(2024, time.March, 21, 12, 0, 0, 0, time.Local)),
		moveTakenOn("b.jpg", time.Date(2025, time.January, 5, 12, 0, 0, 0, time.Local)),
		moveTakenOn("c.jpg", time.Date(2024, time.December, 31, 12, 0, 0, 0, time.Local)),
	}}

	names := make([]string, 0, len(plan.Folders()))
	for _, folder := range plan.Folders() {
		names = append(names, folder.Name)
	}

	assert.True(t, slices.IsSorted(names), "%v should already be in ascending name order", names)
}

func TestFolders_KeepsMovesInPlanOrderWithinAFolder(t *testing.T) {
	day := time.Date(2024, time.March, 21, 0, 0, 0, 0, time.Local)
	plan := grouping.Plan{Moves: []grouping.Move{
		moveTakenOn("second.jpg", day.Add(20*time.Hour)),
		moveTakenOn("first.jpg", day.Add(8*time.Hour)),
	}}

	folders := plan.Folders()

	require.Len(t, folders, 1)
	assert.Equal(t, "/photos/second.jpg", folders[0].Moves[0].SourcePath)
}

func TestFolders_ReturnsNothingForAnEmptyPlan(t *testing.T) {
	assert.Empty(t, grouping.Plan{}.Folders())
}
