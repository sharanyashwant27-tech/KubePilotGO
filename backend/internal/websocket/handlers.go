package websocket

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	gorilla "github.com/gorilla/websocket"
	"github.com/yashs/kubepilotgo/internal/kubernetes"
	"github.com/yashs/kubepilotgo/internal/models"
	"github.com/yashs/kubepilotgo/internal/services"
	"go.uber.org/zap"
	"gorm.io/gorm"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/remotecommand"
)

type Handler struct {
	Kubernetes *kubernetes.Clients
	Scope      *services.ClusterScope
	Log        *zap.Logger
	DB         *gorm.DB
}

func (h *Handler) clients(c *gin.Context) (*kubernetes.Clients, error) {
	if h.Scope != nil {
		return h.Scope.Resolve(c.Request.Context())
	}
	if h.Kubernetes == nil {
		return nil, fmt.Errorf("kubernetes client unavailable")
	}
	return h.Kubernetes, nil
}

func (h *Handler) StreamLogs(c *gin.Context) {
	k8s, err := h.clients(c)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "kubernetes client unavailable"})
		return
	}
	tailLines := int64(200)
	if value := c.Query("tail"); value != "" {
		if parsed, err := strconv.ParseInt(value, 10, 64); err == nil {
			tailLines = parsed
		}
	}
	conn, err := upgrade(c)
	if err != nil {
		h.Log.Warn("websocket upgrade failed", zap.Error(err))
		return
	}
	defer conn.Close()
	conn.SetReadDeadline(time.Now().Add(15 * time.Minute))

	request := k8s.Clientset.CoreV1().Pods(c.Param("ns")).GetLogs(c.Param("name"), &corev1.PodLogOptions{
		Container: c.Query("container"),
		Follow:    c.DefaultQuery("follow", "true") == "true",
		TailLines: &tailLines,
	})
	stream, err := request.Stream(c.Request.Context())
	if err != nil {
		_ = conn.WriteJSON(gin.H{"error": err.Error()})
		return
	}
	defer stream.Close()

	reader := bufio.NewReader(stream)
	for {
		line, readErr := reader.ReadBytes('\n')
		if len(line) > 0 {
			if err := conn.WriteMessage(gorilla.TextMessage, line); err != nil {
				return
			}
		}
		if readErr != nil {
			if readErr != io.EOF {
				_ = conn.WriteJSON(gin.H{"error": readErr.Error()})
			}
			return
		}
	}
}

type resizeQueue struct {
	ch chan remotecommand.TerminalSize
}

func (r *resizeQueue) Next() *remotecommand.TerminalSize {
	size, ok := <-r.ch
	if !ok {
		return nil
	}
	return &size
}

func (h *Handler) Exec(c *gin.Context) {
	k8s, err := h.clients(c)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "kubernetes client unavailable"})
		return
	}
	conn, err := upgrade(c)
	if err != nil {
		h.Log.Warn("exec websocket upgrade failed", zap.Error(err))
		return
	}
	defer conn.Close()
	sessionID := c.Query("sessionId")
	if sessionID == "" {
		sessionID = uuid.NewString()
	}
	conn.SetReadDeadline(time.Now().Add(15 * time.Minute))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(15 * time.Minute))
	})
	_ = conn.WriteJSON(gin.H{"type": "session", "sessionId": sessionID})
	if h.DB != nil {
		var userID *uint
		if value, ok := c.Get("userId"); ok {
			if id, ok := value.(uint); ok {
				userID = &id
			}
		}
		_ = h.DB.Create(&models.AuditLog{
			UserID: userID, Action: "terminal:exec",
			Resource:  c.Param("ns") + "/" + c.Param("name"),
			Details:   "sessionId=" + sessionID + ", container=" + c.Query("container") + ", shell=" + c.DefaultQuery("shell", "/bin/sh"),
			IPAddress: c.ClientIP(),
		}).Error
	}

	request := k8s.Clientset.CoreV1().RESTClient().Post().
		Resource("pods").Name(c.Param("name")).Namespace(c.Param("ns")).SubResource("exec").
		VersionedParams(&corev1.PodExecOptions{
			Container: c.Query("container"), Command: []string{c.DefaultQuery("shell", "/bin/sh")},
			Stdin: true, Stdout: true, Stderr: true, TTY: true,
		}, scheme.ParameterCodec)
	executor, err := remotecommand.NewSPDYExecutor(k8s.Rest, http.MethodPost, request.URL())
	if err != nil {
		_ = conn.WriteJSON(gin.H{"error": err.Error()})
		return
	}

	resizes := &resizeQueue{ch: make(chan remotecommand.TerminalSize, 1)}
	stdin, input := io.Pipe()
	go func() {
		defer input.Close()
		for {
			_, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			_ = conn.SetReadDeadline(time.Now().Add(15 * time.Minute))
			var message map[string]interface{}
			if json.Unmarshal(data, &message) == nil && message["type"] == "resize" {
				cols, _ := message["cols"].(float64)
				rows, _ := message["rows"].(float64)
				select {
				case resizes.ch <- remotecommand.TerminalSize{Width: uint16(cols), Height: uint16(rows)}:
				default:
				}
				continue
			}
			if _, err := input.Write(data); err != nil {
				return
			}
		}
	}()

	err = executor.StreamWithContext(c.Request.Context(), remotecommand.StreamOptions{
		Stdin: stdin, Stdout: &wsWriter{conn}, Stderr: &wsWriter{conn},
		Tty: true, TerminalSizeQueue: resizes,
	})
	if err != nil {
		h.Log.Debug("exec stream ended", zap.Error(err))
	}
}

func upgrade(c *gin.Context) (*gorilla.Conn, error) {
	upgrader := gorilla.Upgrader{CheckOrigin: func(_ *http.Request) bool { return true }}
	for _, protocol := range strings.Split(c.GetHeader("Sec-WebSocket-Protocol"), ",") {
		protocol = strings.TrimSpace(protocol)
		if strings.HasPrefix(protocol, "bearer.") {
			upgrader.Subprotocols = []string{protocol}
			break
		}
	}
	return upgrader.Upgrade(c.Writer, c.Request, nil)
}

type wsWriter struct {
	conn *gorilla.Conn
}

func (w *wsWriter) Write(data []byte) (int, error) {
	if err := w.conn.WriteMessage(gorilla.BinaryMessage, data); err != nil {
		return 0, err
	}
	return len(data), nil
}
