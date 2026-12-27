// Command example receives HiTechCloud Status Page webhooks with gin.
//
//	HITECHCLOUD_STATUS_PAGE_WEBHOOK_SECRET=<secret from the portal> go run ./example
//
// Then point the webhook of your HiTechCloud Status Page account at https://<your host>/webhooks/status-page.
package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	statuspageweb "github.com/hitechcloudvn/hitechcloud-status-page-go-web"
	statuspagegin "github.com/hitechcloudvn/hitechcloud-status-page-go-web/gin"
)

func main() {
	client, err := statuspageweb.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	r := gin.Default()
	r.Use(statuspagegin.Client(client))
	r.POST("/webhooks/status-page", statuspagegin.Webhook(), func(c *gin.Context) {
		e, _ := statuspagegin.Event(c)
		log.Printf("%s %v", e.Type, e.Data)
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	log.Fatal(r.Run(":8080"))
}
