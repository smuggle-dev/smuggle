package service

import (
	"fmt"
	"os"
	"strings"
	"unicode/utf16"
)

// Task Scheduler 1.2 definition: a per-user logon task that starts the agent
// hidden and restarts it on failure. Run as the interactive user (least
// privilege) so it can reach the user's files and Credential Manager.
const taskXMLTemplate = `<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo>
    <Description>smuggle sync agent</Description>
  </RegistrationInfo>
  <Triggers>
    <LogonTrigger>
      <Enabled>true</Enabled>
    </LogonTrigger>
  </Triggers>
  <Principals>
    <Principal id="Author">
      <LogonType>InteractiveToken</LogonType>
      <RunLevel>LeastPrivilege</RunLevel>
    </Principal>
  </Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <AllowHardTerminate>true</AllowHardTerminate>
    <StartWhenAvailable>true</StartWhenAvailable>
    <Hidden>true</Hidden>
    <ExecutionTimeLimit>PT0S</ExecutionTimeLimit>
    <RestartOnFailure>
      <Interval>PT1M</Interval>
      <Count>9999</Count>
    </RestartOnFailure>
  </Settings>
  <Actions Context="Author">
    <Exec>
      <Command>%s</Command>
      <Arguments>daemon --all</Arguments>
    </Exec>
  </Actions>
</Task>
`

func winInstall(bin string) error {
	xml := fmt.Sprintf(taskXMLTemplate, xmlEscape(bin))
	// schtasks expects the XML file in Unicode (UTF-16LE with BOM).
	tmp, err := os.CreateTemp("", "smuggle-task-*.xml")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(toUTF16LE(xml)); err != nil {
		tmp.Close()
		return err
	}
	tmp.Close()

	if out, err := run("schtasks", "/Create", "/TN", winTask, "/XML", tmp.Name(), "/F"); err != nil {
		return fmt.Errorf("schtasks create: %s: %w", out, err)
	}
	_, _ = run("schtasks", "/Run", "/TN", winTask) // start now; ignore if it declines
	return nil
}

func winUninstall() error {
	if out, err := run("schtasks", "/Delete", "/TN", winTask, "/F"); err != nil {
		if strings.Contains(out, "cannot find") {
			return nil
		}
		return fmt.Errorf("schtasks delete: %s: %w", out, err)
	}
	return nil
}

func winStatus() (string, error) {
	if _, err := run("schtasks", "/Query", "/TN", winTask); err != nil {
		return "not installed", nil
	}
	return "installed (Task Scheduler logon task: " + winTask + ")", nil
}

func winStatusJSON() (StatusInfo, error) {
	if _, err := run("schtasks", "/Query", "/TN", winTask); err != nil {
		return StatusInfo{Installed: false}, nil
	}
	return StatusInfo{Installed: true, Active: true, Label: winTask}, nil
}

func toUTF16LE(s string) []byte {
	u := utf16.Encode([]rune(s))
	buf := make([]byte, 0, 2+len(u)*2)
	buf = append(buf, 0xFF, 0xFE) // UTF-16LE BOM
	for _, r := range u {
		buf = append(buf, byte(r), byte(r>>8))
	}
	return buf
}

func xmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return r.Replace(s)
}
