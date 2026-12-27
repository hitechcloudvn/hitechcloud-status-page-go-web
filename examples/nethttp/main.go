// Command nethttp receives HiTechCloud Status Page webhooks with net/http.
//
//	HITECHCLOUD_STATUS_PAGE_WEBHOOK_SECRET=<secret from the portal> go run ./examples/nethttp
//
// Then point the webhook of your HiTechCloud Status Page account at https://<your host>/webhooks/status-page.
package main

import (
	"log"
	"net/http"
	"time"

	statuspageweb "github.com/hitechcloudvn/hitechcloud-status-page-go-web"
)

func main() {
	client, err := statuspageweb.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/webhooks/status-page", statuspageweb.Handler(func(w http.ResponseWriter, r *http.Request, e statuspageweb.Event) {
		// The shared client is available to call the API about the event.
		_, _ = statuspageweb.ClientFrom(r.Context())
		log.Printf("%s %v", e.Type, e.Data)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	server := &http.Server{Addr: ":8080", Handler: statuspageweb.ClientMiddleware(client)(mux), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}
