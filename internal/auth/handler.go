package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(c *gin.Context) {
	var input RegisterInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid json body",
		})
		return
	}

	out, err := h.service.Register(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, out)
}

func (h *Handler) Login(c *gin.Context) {
	var input LoginInput

	if err := c.ShouldBindJSON(&input); err != nil {
		authLoginAttemptsTotal.WithLabelValues("failure").Inc()
		authLoginFailuresTotal.WithLabelValues("invalid_json").Inc()

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid json body",
		})
		return
	}

	out, err := h.service.Login(c.Request.Context(), input)
	if err != nil {
		authLoginAttemptsTotal.WithLabelValues("failure").Inc()
		authLoginFailuresTotal.WithLabelValues("bad_credentials").Inc()

		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	authLoginAttemptsTotal.WithLabelValues("success").Inc()

	c.JSON(http.StatusOK, gin.H{
		"token": out.Token,
	})
}
