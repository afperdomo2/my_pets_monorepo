package expense

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/my-pets/api/internal/validation"
)

// Handler contiene las dependencias HTTP de gastos.
type Handler struct {
	repo Repository
}

// NewHandler construye un Handler con el repositorio dado.
func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

func ownerID(c *gin.Context) string {
	return c.GetString("userID")
}

func parseDateQuery(raw, field string) (*time.Time, string) {
	if raw == "" {
		return nil, ""
	}
	parsed, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return nil, "fecha " + field + " inválida"
	}
	return &parsed, ""
}

// List maneja GET /api/v1/expenses
//
//	@Summary	Listar gastos
//	@Description	Lista los gastos del usuario autenticado con filtros y paginación.
//	@Tags		expenses
//	@Produce	json
//	@Security	CookieAuth
//	@Param		page		query		int						false	"Número de página"
//	@Param		per_page	query		int						false	"Elementos por página"
//	@Param		pet_id		query		string					false	"ID de mascota"
//	@Param		category	query		string					false	"Categoría"
//	@Param		from		query		string					false	"Fecha desde YYYY-MM-DD"
//	@Param		to			query		string					false	"Fecha hasta YYYY-MM-DD"
//	@Success	200			{object}	map[string]interface{}	"data, total, page, per_page, total_pages"
//	@Router		/api/v1/expenses [get]
func (h *Handler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "10"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}
	from, errMsg := parseDateQuery(c.Query("from"), "from")
	if errMsg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": errMsg})
		return
	}
	to, errMsg := parseDateQuery(c.Query("to"), "to")
	if errMsg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": errMsg})
		return
	}
	items, total, err := h.repo.List(c.Request.Context(), ownerID(c), ListFilters{
		PetID: c.Query("pet_id"), Category: c.Query("category"), From: from, To: to,
	}, page, perPage)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener gastos"})
		return
	}
	totalPages := int(math.Ceil(float64(total) / float64(perPage)))
	c.JSON(http.StatusOK, gin.H{
		"data": items, "total": total, "page": page, "per_page": perPage, "total_pages": totalPages,
	})
}

// Create maneja POST /api/v1/expenses
//
//	@Summary	Crear gasto
//	@Description	Registra un gasto, opcionalmente asociado a una mascota.
//	@Tags		expenses
//	@Accept		json
//	@Produce	json
//	@Security	CookieAuth
//	@Param		expense	body		CreatePayload			true	"Datos del gasto"
//	@Success	201		{object}	map[string]interface{}	"data: Expense"
//	@Failure	400		{object}	map[string]string		"error de validación"
//	@Failure	404		{object}	map[string]string		"mascota no encontrada"
//	@Router		/api/v1/expenses [post]
func (h *Handler) Create(c *gin.Context) {
	var payload CreatePayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Translate(err)})
		return
	}
	item, err := h.repo.Create(c.Request.Context(), ownerID(c), payload)
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "mascota no encontrada"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al crear gasto"})
		return
	}
	c.Header("Location", "/api/v1/expenses/"+item.ID)
	c.JSON(http.StatusCreated, gin.H{"data": item})
}

// Update maneja PUT /api/v1/expenses/:id
//
//	@Summary	Actualizar gasto
//	@Description	Actualiza un gasto existente.
//	@Tags		expenses
//	@Accept		json
//	@Produce	json
//	@Security	CookieAuth
//	@Param		id		path		string					true	"ID del gasto"
//	@Param		expense	body		UpdatePayload			true	"Datos actualizados"
//	@Success	200		{object}	map[string]interface{}	"data: Expense"
//	@Failure	404		{object}	map[string]string		"no encontrado"
//	@Router		/api/v1/expenses/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	var payload UpdatePayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Translate(err)})
		return
	}
	item, err := h.repo.Update(c.Request.Context(), id, ownerID(c), payload)
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "gasto no encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al actualizar gasto"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": item})
}

// Delete maneja DELETE /api/v1/expenses/:id
//
//	@Summary	Eliminar gasto
//	@Description	Elimina un gasto del usuario autenticado.
//	@Tags		expenses
//	@Produce	json
//	@Security	CookieAuth
//	@Param		id	path		string					true	"ID del gasto"
//	@Success	200	{object}	map[string]string		"mensaje de confirmación"
//	@Failure	404	{object}	map[string]string		"no encontrado"
//	@Router		/api/v1/expenses/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	err := h.repo.Delete(c.Request.Context(), id, ownerID(c))
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "gasto no encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al eliminar gasto"})
		return
	}
	c.Status(http.StatusNoContent)
}

// Summary maneja GET /api/v1/expenses/summary
//
//	@Summary	Resumen de gastos
//	@Description	Devuelve totales por moneda y categoría para el rango y mascota indicados.
//	@Tags		expenses
//	@Produce	json
//	@Security	CookieAuth
//	@Param		pet_id	query		string					false	"ID de mascota"
//	@Param		from	query		string					false	"Fecha desde YYYY-MM-DD"
//	@Param		to		query		string					false	"Fecha hasta YYYY-MM-DD"
//	@Success	200		{object}	map[string]interface{}	"data: SummaryReport"
//	@Failure	400		{object}	map[string]string		"fecha inválida"
//	@Router		/api/v1/expenses/summary [get]
func (h *Handler) Summary(c *gin.Context) {
	from, errMsg := parseDateQuery(c.Query("from"), "from")
	if errMsg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": errMsg})
		return
	}
	to, errMsg := parseDateQuery(c.Query("to"), "to")
	if errMsg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": errMsg})
		return
	}
	report, err := h.repo.Summary(c.Request.Context(), ownerID(c), SummaryFilters{
		PetID: c.Query("pet_id"), From: from, To: to,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener resumen de gastos"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": report})
}
