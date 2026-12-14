package main

import (
	"log/slog"
	"net/http"

	"github.com/edddddr/pulse/internal/chat"
	"github.com/gin-gonic/gin"
)

const page = `<input id="m"><button onclick="ws.send(m.value)">send</button><pre id="log"></pre>
<script>
const ws = new WebSocket("ws://" + location.host + "/ws" + location.search);
ws.onmessage = e => log.textContent += e.data + "\n";
ws.onclose = e => log.textContent += "closed " + e.code + "\n";
</script>`

func main() {
	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(page))
	})	
	hub := chat.NewHub()
	go hub.Run()
	r.GET("/ws", func(c *gin.Context){ hub.ServeWS(c.Writer, c.Request)})
	if err := r.Run(":8080"); err != nil {
		slog.Error("server stopped", "err", err)
	}
}

// func echo(c *gin.Context) {
// 	ctx := c.Request.Context()

// 	conn, err := websocket.Accept(c.Writer, c.Request, nil)
// 	if err != nil {
// 		slog.WarnContext(ctx, "websocket accept failed", "err", err)
// 		return
// 	}
// 	defer conn.CloseNow() // safety net: always release the socket

// 	conn.SetReadLimit(4096) // max bytes per message
// 	slog.InfoContext(ctx, "client connected", "remote", c.ClientIP())

// 	for {
// 		typ, data, err := conn.Read(ctx) // blocks until a message arrives
// 		if err != nil {
// 			slog.InfoContext(ctx, "client gone",
// 				"close_status", websocket.CloseStatus(err), "err", err)
// 			return
// 		}
// 		wctx, cancel := context.WithTimeout(ctx, 5*time.Second)
// 		err = conn.Write(wctx, typ, data)
// 		cancel()
// 		if err != nil {
// 			slog.WarnContext(ctx, "write failed", "err", err)
// 			return
// 		}
// 	}
// }