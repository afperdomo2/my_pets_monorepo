package medication

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/my-pets/api/internal/validation"
)

// Handler contiene las dependencias HTTP del dominio de medicamentos.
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

func parseID(c *gin.Context) (string, bool) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return "", false
	}
	return id, true
}

func validateScheduleDates(startDate string, endDate *string) bool {
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return false
	}
	if endDate != nil && *endDate != "" {
		end, err := time.Parse("2006-01-02", *endDate)
		if err != nil || end.Before(start) {
			return false
		}
	}
	return true
}

// List maneja GET /api/v1/medications
//
//	@Summary	Listar medicamentos del usuario
//	@Description	Lista los medicamentos del usuario autenticado, opcionalmente filtrados por mascota y estado.
//	@Tags		medications
//	@Produce	json
//	@Security	CookieAuth
//	@Param		pet_id	query		string					false	"ID de la mascota"
//	@Param		status	query		string					false	"Estado (active, paused, finished)"
//	@Success	200		{object}	map[string]interface{}	"data: []Medication"
//	@Failure	401		{object}	map[string]string		"autenticación requerida"
//	@Failure	500		{object}	map[string]string		"mensaje de error"
//	@Router		/api/v1/medications [get]
func (h *Handler) List(c *gin.Context) {
	petID := c.Query("pet_id")
	status := c.Query("status")
	if status != "" && status != "active" && status != "paused" && status != "finished" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "estado inválido"})
		return
	}
	meds, err := h.repo.List(c.Request.Context(), ownerID(c), petID, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener medicamentos"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": meds})
}

// GetByID maneja GET /api/v1/medications/:id
//
//	@Summary	Obtener medicamento por ID
//	@Description	Obtiene un medicamento del usuario autenticado.
//	@Tags		medications
//	@Produce	json
//	@Security	CookieAuth
//	@Param		id	path		string					true	"ID del medicamento"
//	@Success	200	{object}	map[string]interface{}	"data: Medication"
//	@Failure	404	{object}	map[string]string		"no encontrado"
//	@Router		/api/v1/medications/{id} [get]
func (h *Handler) GetByID(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	med, err := h.repo.GetByID(c.Request.Context(), id, ownerID(c))
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "medicamento no encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener medicamento"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": med})
}

// Create maneja POST /api/v1/medications
//
//	@Summary	Crear medicamento o tratamiento
//	@Description	Crea un medicamento con su pauta de administración.
//	@Tags		medications
//	@Accept		json
//	@Produce	json
//	@Security	CookieAuth
//	@Param		medication	body		CreatePayload			true	"Datos del medicamento"
//	@Success	201			{object}	map[string]interface{}	"data: Medication"
//	@Failure	400			{object}	map[string]string		"error de validación"
//	@Failure	404			{object}	map[string]string		"mascota no encontrada"
//	@Router		/api/v1/medications [post]
func (h *Handler) Create(c *gin.Context) {
	var payload CreatePayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Translate(err)})
		return
	}
	if !validateScheduleDates(payload.StartDate, payload.EndDate) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "rango de fechas inválido"})
		return
	}
	times, err := NormalizeTimes(payload.Times)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := ValidateSchedule(payload.FrequencyType, payload.IntervalValue, times); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if payload.FrequencyType != "every_days" {
		payload.IntervalValue = nil
	}
	payload.Times = times
	med, err := h.repo.Create(c.Request.Context(), ownerID(c), payload, times)
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "mascota no encontrada"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al crear medicamento"})
		return
	}
	c.Header("Location", "/api/v1/medications/"+med.ID)
	c.JSON(http.StatusCreated, gin.H{"data": med})
}

// Update maneja PUT /api/v1/medications/:id
//
//	@Summary	Actualizar medicamento
//	@Description	Actualiza los datos de un medicamento existente.
//	@Tags		medications
//	@Accept		json
//	@Produce	json
//	@Security	CookieAuth
//	@Param		id			path		string					true	"ID del medicamento"
//	@Param		medication	body		UpdatePayload			true	"Datos actualizados"
//	@Success	200			{object}	map[string]interface{}	"data: Medication"
//	@Failure	400			{object}	map[string]string		"error de validación"
//	@Failure	404			{object}	map[string]string		"no encontrado"
//	@Router		/api/v1/medications/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var payload UpdatePayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Translate(err)})
		return
	}
	if !validateScheduleDates(payload.StartDate, payload.EndDate) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "rango de fechas inválido"})
		return
	}
	times, err := NormalizeTimes(payload.Times)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := ValidateSchedule(payload.FrequencyType, payload.IntervalValue, times); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if payload.FrequencyType != "every_days" {
		payload.IntervalValue = nil
	}
	payload.Times = times
	med, err := h.repo.Update(c.Request.Context(), id, ownerID(c), payload, times)
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "medicamento no encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al actualizar medicamento"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": med})
}

// UpdateStatus maneja PATCH /api/v1/medications/:id/status
//
//	@Summary	Cambiar estado de un medicamento
//	@Description	Pausa, reanuda o finaliza un tratamiento.
//	@Tags		medications
//	@Accept		json
//	@Produce	json
//	@Security	CookieAuth
//	@Param		id		path		string					true	"ID del medicamento"
//	@Param		status	body		StatusPayload			true	"Nuevo estado"
//	@Success	200		{object}	map[string]interface{}	"data: Medication"
//	@Failure	404		{object}	map[string]string		"no encontrado"
//	@Router		/api/v1/medications/{id}/status [patch]
func (h *Handler) UpdateStatus(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var payload StatusPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Translate(err)})
		return
	}
	med, err := h.repo.UpdateStatus(c.Request.Context(), id, ownerID(c), payload.Status)
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "medicamento no encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al actualizar estado"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": med})
}

// Delete maneja DELETE /api/v1/medications/:id
//
//	@Summary	Eliminar medicamento
//	@Description	Elimina un medicamento y su historial de tomas.
//	@Tags		medications
//	@Produce	json
//	@Security	CookieAuth
//	@Param		id	path		string					true	"ID del medicamento"
//	@Success	200	{object}	map[string]string		"mensaje de confirmación"
//	@Failure	404	{object}	map[string]string		"no encontrado"
//	@Router		/api/v1/medications/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	err := h.repo.Delete(c.Request.Context(), id, ownerID(c))
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "medicamento no encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al eliminar medicamento"})
		return
	}
	c.Status(http.StatusNoContent)
}

// Today maneja GET /api/v1/medications/today
//
//	@Summary	Agenda de medicamentos del día
//	@Description	Devuelve las tomas programadas para la fecha indicada y los medicamentos a demanda activos.
//	@Tags		medications
//	@Produce	json
//	@Security	CookieAuth
//	@Param		date	query		string					false	"Fecha YYYY-MM-DD (por defecto hoy)"
//	@Success	200		{object}	map[string]interface{}	"data: TodayResponse"
//	@Failure	400		{object}	map[string]string		"fecha inválida"
//	@Router		/api/v1/medications/today [get]
func (h *Handler) Today(c *gin.Context) {
	now := time.Now().UTC()
	date := now
	if raw := c.Query("date"); raw != "" {
		parsed, err := time.Parse("2006-01-02", raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "fecha inválida"})
			return
		}
		date = parsed
	}
	resp, err := h.repo.Today(c.Request.Context(), ownerID(c), date, now)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener agenda de medicamentos"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": resp})
}

// ListLogs maneja GET /api/v1/medications/:id/logs
//
//	@Summary	Historial de tomas de un medicamento
//	@Description	Lista los registros de tomas administradas u omitidas.
//	@Tags		medications
//	@Produce	json
//	@Security	CookieAuth
//	@Param		id	path		string					true	"ID del medicamento"
//	@Success	200	{object}	map[string]interface{}	"data: []MedicationLog"
//	@Failure	404	{object}	map[string]string		"no encontrado"
//	@Router		/api/v1/medications/{id}/logs [get]
func (h *Handler) ListLogs(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	logs, err := h.repo.ListLogs(c.Request.Context(), id, ownerID(c))
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "medicamento no encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener tomas"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": logs})
}

// CreateLog maneja POST /api/v1/medications/:id/logs
//
//	@Summary	Registrar toma de medicamento
//	@Description	Registra una toma como administrada u omitida.
//	@Tags		medications
//	@Accept		json
//	@Produce	json
//	@Security	CookieAuth
//	@Param		id		path		string					true	"ID del medicamento"
//	@Param		log		body		LogPayload				true	"Datos de la toma"
//	@Success	201		{object}	map[string]interface{}	"data: MedicationLog"
//	@Failure	400		{object}	map[string]string		"toma inválida"
//	@Failure	409		{object}	map[string]string		"toma ya registrada"
//	@Router		/api/v1/medications/{id}/logs [post]
func (h *Handler) CreateLog(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var payload LogPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Translate(err)})
		return
	}
	times, err := NormalizeTimes([]string{payload.ScheduledTime})
	if err != nil || len(times) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "horario inválido: debe tener formato HH:MM"})
		return
	}
	payload.ScheduledTime = times[0]
	log, err := h.repo.CreateLog(c.Request.Context(), id, ownerID(c), payload, time.Now().UTC())
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "medicamento no encontrado"})
		return
	}
	if errors.Is(err, ErrAlreadyLogged) {
		c.JSON(http.StatusConflict, gin.H{"error": "esta toma ya fue registrada"})
		return
	}
	if errors.Is(err, ErrInvalid) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "la toma no corresponde a un horario programado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al registrar toma"})
		return
	}
	c.Header("Location", "/api/v1/medication-logs/"+log.ID)
	c.JSON(http.StatusCreated, gin.H{"data": log})
}

// DeleteLog maneja DELETE /api/v1/medication-logs/:id
//
//	@Summary	Deshacer registro de toma
//	@Description	Elimina un registro de toma para permitir corregir el estado.
//	@Tags		medications
//	@Produce	json
//	@Security	CookieAuth
//	@Param		id	path		string					true	"ID del registro de toma"
//	@Success	200	{object}	map[string]string		"mensaje de confirmación"
//	@Failure	404	{object}	map[string]string		"no encontrado"
//	@Router		/api/v1/medication-logs/{id} [delete]
func (h *Handler) DeleteLog(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	err := h.repo.DeleteLog(c.Request.Context(), id, ownerID(c))
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "registro de toma no encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al eliminar registro de toma"})
		return
	}
	c.Status(http.StatusNoContent)
}
