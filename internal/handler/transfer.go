package handler

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"

	"goxend/internal/domain"
	"goxend/internal/service"
)

type Transfer struct {
	svc *service.TransferService
}

func NewTransfer(svc *service.TransferService) *Transfer {
	return &Transfer{svc: svc}
}

func actorID(c *gin.Context) string {
	v, _ := c.Get("actor_id")
	s, _ := v.(string)
	return s
}

type createTransferRequest struct {
	RecipientID string `json:"recipient_id" binding:"required"`
	FileName    string `json:"file_name" binding:"required"`
	FileSize    int64  `json:"file_size" binding:"required"`
	MIMEType    string `json:"mime_type"`
}

func (h *Transfer) Create(c *gin.Context) {
	var req createTransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body")
		return
	}
	t, err := h.svc.Create(c.Request.Context(), actorID(c), service.CreateInput{
		RecipientID: req.RecipientID, FileName: req.FileName, FileSize: req.FileSize, MIMEType: req.MIMEType,
	})
	if err != nil {
		writeTransferError(c, err)
		return
	}
	OK(c, http.StatusCreated, "Transfer created", t)
}

func (h *Transfer) List(c *gin.Context) {
	OK(c, http.StatusOK, "Transfers listed", h.svc.List(c.Request.Context(), actorID(c)))
}

func (h *Transfer) Get(c *gin.Context) {
	t, err := h.svc.Get(c.Request.Context(), actorID(c), c.Param("id"))
	if err != nil {
		writeTransferError(c, err)
		return
	}
	OK(c, http.StatusOK, "Transfer details", t)
}

func (h *Transfer) Accept(c *gin.Context) {
	t, err := h.svc.Accept(c.Request.Context(), actorID(c), c.Param("id"))
	if err != nil {
		writeTransferError(c, err)
		return
	}
	OK(c, http.StatusOK, "Transfer accepted", t)
}

func (h *Transfer) Reject(c *gin.Context) {
	t, err := h.svc.Reject(c.Request.Context(), actorID(c), c.Param("id"))
	if err != nil {
		writeTransferError(c, err)
		return
	}
	OK(c, http.StatusOK, "Transfer rejected", t)
}

func (h *Transfer) Cancel(c *gin.Context) {
	t, err := h.svc.Cancel(c.Request.Context(), actorID(c), c.Param("id"))
	if err != nil {
		writeTransferError(c, err)
		return
	}
	OK(c, http.StatusOK, "Transfer cancelled", t)
}

// Upload streams the raw request body; the client must be the sender of an accepted transfer.
func (h *Transfer) Upload(c *gin.Context) {
	t, err := h.svc.UploadContent(c.Request.Context(), actorID(c), c.Param("id"), c.Request.Body)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return // client/cancel already terminated the upload; nothing to write to
		}
		writeTransferError(c, err)
		return
	}
	OK(c, http.StatusOK, "Upload completed", t)
}

func (h *Transfer) ClearHistory(c *gin.Context) {
	n := h.svc.ClearHistory(actorID(c))
	OK(c, http.StatusOK, "History cleared", gin.H{"deleted": n})
}

func (h *Transfer) Download(c *gin.Context) {
	t, file, err := h.svc.OpenDownload(c.Request.Context(), actorID(c), c.Param("id"))
	if err != nil {
		writeTransferError(c, err)
		return
	}
	defer func() { _ = file.Close() }()
	c.Header("Content-Disposition", contentDisposition(t.FileName))
	c.Header("Content-Type", t.MIMEType)
	http.ServeContent(c.Writer, c.Request, t.FileName, t.UpdatedAt, file)
}

func contentDisposition(name string) string {
	fallback := strings.Map(func(r rune) rune {
		if r == '"' || r == '\\' || r == '/' || r < 0x20 || r > 0x7e {
			return '_'
		}
		return r
	}, name)
	if fallback == "" {
		fallback = "file"
	}
	return `attachment; filename="` + fallback + `"; filename*=UTF-8''` + url.PathEscape(name)
}

func writeTransferError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrTransferNotFound):
		Fail(c, http.StatusNotFound, "TRANSFER_NOT_FOUND", "Transfer not found")
	case errors.Is(err, domain.ErrFileNotFound):
		Fail(c, http.StatusNotFound, "NOT_FOUND", "File not found")
	case errors.Is(err, domain.ErrForbidden):
		Fail(c, http.StatusForbidden, "FORBIDDEN", "Forbidden")
	case errors.Is(err, domain.ErrInvalidState):
		Fail(c, http.StatusConflict, "INVALID_STATE", "Transfer is not in a state that allows this action")
	case errors.Is(err, domain.ErrSizeTooLarge):
		Fail(c, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "File exceeds maximum size")
	case errors.Is(err, domain.ErrSizeMismatch):
		Fail(c, http.StatusUnprocessableEntity, "TRANSFER_SIZE_MISMATCH", "Received size does not match declared size")
	case errors.Is(err, domain.ErrTransferBusy):
		Fail(c, http.StatusTooManyRequests, "TRANSFER_BUSY", "Too many concurrent transfers; try again shortly")
	case errors.Is(err, domain.ErrInvalidTransfer):
		Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	default:
		Fail(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Internal server error")
	}
}
