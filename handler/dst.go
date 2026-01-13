package handler

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"meocoder.me/dst/utils"
)

const DST_LOG = "/home/nguyendh/.klei/DoNotStarveTogether/MyDediServer/Master/server_log.txt"

// Announce godoc
// @Summary Gửi announce message
// @Tags DST
// @Param msg query string true "Message"
// @Security ApiKeyAuth
// @Success 200 {object} map[string]string
// @Router /admin/dst/announce [get]
func Announce(c *gin.Context) {
	msg := c.Query("msg")
	if msg == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing msg"})
		return
	}

	err := utils.SendDSTCommand(
		fmt.Sprintf(`c_announce("%s")`, msg),
	)

	if err != nil {
		c.JSON(500, gin.H{"error": "failed"})
		return
	}

	c.JSON(200, gin.H{"status": "sent", "msg": msg})
}

// PlayerCount godoc
// @Summary Số người chơi online
// @Tags DST
// @Security ApiKeyAuth
// @Success 200 {object} map[string]string
// @Router /admin/dst/player_count [get]
func PlayerCount(c *gin.Context) {
	utils.SendDSTCommand(
		"print('@@DST_PLAYER_COUNT@@=' .. #TheNet:GetClientTable())",
	)

	time.Sleep(300 * time.Millisecond)

	count, err := utils.ReadPlayerCount()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"players": count,
	})
}

// Players godoc
// @Summary Danh sách player online
// @Tags DST
// @Security ApiKeyAuth
// @Success 200 {object} map[string]string
// @Router /admin/dst/players [get]
func Players(c *gin.Context) {
	utils.SendDSTCommand(
		"for i,v in ipairs(TheNet:GetClientTable()) do print('@@DST_PLAYER@@='..v.name..'|'..v.userid) end",
	)

	players := utils.ReadPlayers()

	c.JSON(200, gin.H{
		"count":   len(players),
		"players": players,
	})
}

// ServerStatus godoc
// @Summary Trạng thái server
// @Tags DST
// @Security ApiKeyAuth
// @Success 200 {object} map[string]string
// @Router /admin/dst/status [get]
func ServerStatus(c *gin.Context) {
	if utils.IsServerRunning() {
		c.JSON(200, gin.H{"status": "running"})
	} else {
		c.JSON(200, gin.H{"status": "stopped"})
	}
}
