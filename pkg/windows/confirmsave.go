package windows

import (
	"fyne.io/fyne/v2/dialog"
	symbol "github.com/roffe/ecusymbol"
)

const t8mcpSaveWarning = `These values include the limits the MCP uses to catch a throttle
that opens more than the driver asked for. A wrong value can let a
runaway throttle through, or put a healthy car in limp home.

Save the change?`

// confirmSave runs save, for a T8 MCP binary only once the user has accepted
// the warning.
func (mw *MainWindow) confirmSave(save func()) {
	if _, isMCP := mw.fw.(*symbol.T8MCPFile); !isMCP {
		save()
		return
	}
	dialog.ShowConfirm("Throttle safety limits", t8mcpSaveWarning, func(ok bool) {
		if ok {
			save()
		}
	}, mw.Window)
}
