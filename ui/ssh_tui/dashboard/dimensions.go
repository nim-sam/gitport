package dashboard

import "github.com/gitport-dev/gitport/pkg/sizable"

// The dimension struct holds the width and height value of
// a ui component. This struct was created in an effort to reduce
// redundancy in dimension variables naming. (i.e. generliaze dimension specs)
type dimension struct {
	width  int
	height int
}

func (d dimension) Width() int  { return d.width }
func (d dimension) Height() int { return d.height }

func (d dimension) ApplyTo(m sizable.Sizable) {
	m.Width(d.width)
	m.Height(d.height)
}

// Dimensions struct holding the heigh and width values for each component
type DimensionSpecs struct {

	/* General outer and inner dimensions */
	TerminalWindow dimension
	InnerWindow    dimension

	/* Bi-panel compositions where the left and right panel
	 * take up exactly half of the inner width */
	LeftHalf  dimension
	RightHalf dimension

	/* Left third / Right two-thirds panel configuration */
	LeftThird      dimension
	RightTwoThirds dimension

	// Pop-up window dimensions
	PopUp dimension

	/* Generic UI elements */
	Navigator dimension
	Help      dimension

	/* Server Overview Tab */
	ServerSettings dimension
	CommitGraph    dimension

	/* User Management Tab */
	UserList                dimension
	UserDetails             dimension
	UserCreationForm        dimension
	UserModificationForm    dimension
	ConfirmUserDeletionForm dimension
	InvitePopup             dimension

	/* Commit History */
	CommitHistory  dimension
	CommitViewport dimension

	/* Server Logs */
	ServerLogs dimension
}

// Recalculates the dimensions of each component based on the passed
// by values of <width> and <height>, originating form the dashboard model'
// received WindowMsg values
func (d *DimensionSpecs) Update(width int, height int) {

	/* UI Tiling */

	// Updating window terminal dimensions
	d.TerminalWindow.width = width - 2
	d.TerminalWindow.height = height - 2

	d.InnerWindow.width = int(float32(d.TerminalWindow.width) * 0.9)
	d.InnerWindow.height = int(float32(d.TerminalWindow.height) * 0.6)

	// Updating tiling configurations
	d.LeftHalf.width = int(float32(d.InnerWindow.width) * 0.5)
	d.LeftHalf.height = d.InnerWindow.height

	d.LeftThird.width = min(d.LeftHalf.width+2, 50)
	d.LeftThird.height = d.InnerWindow.height

	d.RightTwoThirds.width = d.InnerWindow.width + 2 - d.LeftThird.width
	d.RightTwoThirds.height = int(float32(d.InnerWindow.height))

	d.RightHalf.width = d.InnerWindow.width - d.LeftHalf.width
	d.RightHalf.height = d.InnerWindow.height

	d.PopUp.width = d.RightHalf.width
	d.PopUp.height = int(float32(d.InnerWindow.height) * 2 / 3)

	/* UI Tabs */

	// Server Settings
	d.ServerSettings = d.LeftThird
	d.CommitGraph = d.RightTwoThirds

	// User mangements
	d.UserList = d.LeftHalf
	d.UserDetails = d.RightHalf

	// Commit History
	d.CommitHistory = d.LeftHalf
	d.CommitViewport = d.RightHalf
	d.UserCreationForm = d.PopUp
	d.UserModificationForm = d.PopUp
	d.ConfirmUserDeletionForm = d.PopUp
	d.InvitePopup = d.PopUp

	// Server Logs
	d.ServerLogs = d.InnerWindow

	/* UI Components */

	d.Navigator.width = d.InnerWindow.width
	d.Help.width = d.InnerWindow.width
}
