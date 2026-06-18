package audio

import (
	"audio_recorder/internal/pulse"
	"fmt"
	"os/exec"
)

var recCmd *exec.Cmd

func StartRecord(s pulse.Source) error {
	recCmd = exec.Command("pw-record",
		"--target="+s.ID,
		"capture.wav",
	)

	if err := recCmd.Start(); err != nil {
		return fmt.Errorf("failed to start the record %s", err)
	}

	return nil
}

func StopRecord() error {
	if recCmd != nil && recCmd.Process != nil {
		return recCmd.Process.Kill()
	}
	return fmt.Errorf("no recording procces to stop")
}
