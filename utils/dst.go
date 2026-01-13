package utils

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const (
	ScreenName = "dst-master"
	DST_LOG    = "/home/nguyendh/.klei/DoNotStarveTogether/MyDediServer/Master/server_log.txt"
)

func SendDSTCommand(cmd string) error {
	fullCmd := fmt.Sprintf(
		`screen -S %s -p 0 -X stuff '%s\r'`,
		ScreenName,
		cmd,
	)
	return exec.Command("bash", "-c", fullCmd).Run()
}

func IsServerRunning() bool {
	cmd := exec.Command("bash", "-c", "screen -list | grep "+ScreenName)
	return cmd.Run() == nil
}

func ReadPlayerCount() (int, error) {
	data, err := os.ReadFile(DST_LOG)
	if err != nil {
		return 0, err
	}

	lines := strings.Split(string(data), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])

		if strings.HasPrefix(line, "@@DST_PLAYER_COUNT@@=") {
			val := strings.TrimPrefix(line, "@@DST_PLAYER_COUNT@@=")
			return strconv.Atoi(val)
		}
	}

	return 0, errors.New("player count not found")
}

func ReadPlayers() []map[string]string {
	time.Sleep(300 * time.Millisecond)

	data, err := os.ReadFile(DST_LOG)
	if err != nil {
		return nil
	}

	lines := strings.Split(string(data), "\n")

	var players []map[string]string

	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])

		// ✅ chỉ nhận output Lua thật
		if !strings.HasPrefix(line, "@@DST_PLAYER@@=") {
			continue
		}

		val := strings.TrimPrefix(line, "@@DST_PLAYER@@=")
		parts := strings.SplitN(val, "|", 2)
		if len(parts) != 2 {
			continue
		}

		players = append(players, map[string]string{
			"name":   strings.TrimSpace(parts[0]),
			"userid": strings.TrimSpace(parts[1]),
		})
	}

	return players
}
