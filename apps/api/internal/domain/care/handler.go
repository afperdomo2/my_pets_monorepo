package care

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/my-pets/api/internal/validation"
)

// Handler contiene las dependencias HTTP de rutina diaria.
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

// ListTasks maneja GET /api/v1/care-tasks
//
//	@Summary	Listar tareas de rutina
//	@Description	Lista las tareas de rutina del usuario autenticado, opcionalmente filtradas por mascota y estado activo.
//	@Tags		care
//	@Produce	json
//	@Security	CookieAuth
//	@Param		pet_id	query		string					false	"ID de la mascota"
//	@Param		active	query		bool					false	"Filtrar por activas/inactivas"
//	@Success	200		{object}	map[string]interface{}	"data: []CareTask"
//	@Failure	400		{object}	map[string]string		"parámetro inválido"
//	@Router		/api/v1/care-tasks [get]
func (h *Handler) ListTasks(c *gin.Context) {
	petID := c.Query("pet_id")
	var active *bool
	if raw := c.Query("active"); raw != "" {
		switch raw {
		case "true":
			v := true
			active = &v
		case "false":
			v := false
			active = &v
		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": "parámetro active inválido"})
			return
		}
	}
	tasks, err := h.repo.ListTasks(c.Request.Context(), ownerID(c), petID, active)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener tareas"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": tasks})
}

// CreateTask maneja POST /api/v1/care-tasks
//
//	@Summary	Crear tarea de rutina
//	@Description	Crea una tarea recurrente de cuidado diario para una mascota.
//	@Tags		care
//	@Accept		json
//	@Produce	json
//	@Security	CookieAuth
//	@Param		task	body		CreateTaskPayload		true	"Datos de la tarea"
//	@Success	201		{object}	map[string]interface{}	"data: CareTask"
//	@Failure	400		{object}	map[string]string		"error de validación"
//	@Failure	404		{object}	map[string]string		"mascota no encontrada"
//	@Router		/api/v1/care-tasks [post]
func (h *Handler) CreateTask(c *gin.Context) {
	var payload CreateTaskPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Translate(err)})
		return
	}
	times, err := NormalizeTimes(payload.Times)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	weekdays, err := NormalizeWeekdays(payload.Weekdays)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := ValidateSchedule(payload.FrequencyType, payload.IntervalValue, weekdays, times); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if payload.FrequencyType != "every_days" {
		payload.IntervalValue = nil
	}
	if payload.FrequencyType != "weekly" {
		weekdays = []int{}
	}
	payload.Times = times
	payload.Weekdays = weekdays
	task, err := h.repo.CreateTask(c.Request.Context(), ownerID(c), payload, times, weekdays)
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "mascota no encontrada"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al crear tarea"})
		return
	}
	c.Header("Location", "/api/v1/care-tasks/"+task.ID)
	c.JSON(http.StatusCreated, gin.H{"data": task})
}

// UpdateTask maneja PUT /api/v1/care-tasks/:id
//
//	@Summary	Actualizar tarea de rutina
//	@Description	Actualiza una tarea de rutina existente.
//	@Tags		care
//	@Accept		json
//	@Produce	json
//	@Security	CookieAuth
//	@Param		id		path		string					true	"ID de la tarea"
//	@Param		task	body		UpdateTaskPayload		true	"Datos actualizados"
//	@Success	200		{object}	map[string]interface{}	"data: CareTask"
//	@Failure	400		{object}	map[string]string		"error de validación"
//	@Failure	404		{object}	map[string]string		"no encontrada"
//	@Router		/api/v1/care-tasks/{id} [put]
func (h *Handler) UpdateTask(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var payload UpdateTaskPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Translate(err)})
		return
	}
	times, err := NormalizeTimes(payload.Times)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	weekdays, err := NormalizeWeekdays(payload.Weekdays)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := ValidateSchedule(payload.FrequencyType, payload.IntervalValue, weekdays, times); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if payload.FrequencyType != "every_days" {
		payload.IntervalValue = nil
	}
	if payload.FrequencyType != "weekly" {
		weekdays = []int{}
	}
	payload.Times = times
	payload.Weekdays = weekdays
	task, err := h.repo.UpdateTask(c.Request.Context(), id, ownerID(c), payload, times, weekdays)
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "tarea no encontrada"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al actualizar tarea"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": task})
}

// DeleteTask maneja DELETE /api/v1/care-tasks/:id
//
//	@Summary	Eliminar tarea de rutina
//	@Description	Elimina una tarea y su historial de cumplimiento.
//	@Tags		care
//	@Produce	json
//	@Security	CookieAuth
//	@Param		id	path		string					true	"ID de la tarea"
//	@Success	200	{object}	map[string]string		"mensaje de confirmación"
//	@Failure	404	{object}	map[string]string		"no encontrada"
//	@Router		/api/v1/care-tasks/{id} [delete]
func (h *Handler) DeleteTask(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	err := h.repo.DeleteTask(c.Request.Context(), id, ownerID(c))
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "tarea no encontrada"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al eliminar tarea"})
		return
	}
	c.Status(http.StatusNoContent)
}

// Today maneja GET /api/v1/care-tasks/today
//
//	@Summary	Tareas de rutina del día
//	@Description	Devuelve las ocurrencias de tareas de rutina para la fecha indicada con su estado.
//	@Tags		care
//	@Produce	json
//	@Security	CookieAuth
//	@Param		date	query		string					false	"Fecha YYYY-MM-DD (por defecto hoy)"
//	@Success	200		{object}	map[string]interface{}	"data: TodayResponse"
//	@Failure	400		{object}	map[string]string		"fecha inválida"
//	@Router		/api/v1/care-tasks/today [get]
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener rutina del día"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": resp})
}

// ListLogs maneja GET /api/v1/care-logs
//
//	@Summary	Historial de rutina
//	@Description	Lista los registros de cumplimiento de tareas de rutina.
//	@Tags		care
//	@Produce	json
//	@Security	CookieAuth
//	@Param		pet_id	query		string					false	"ID de la mascota"
//	@Param		from	query		string					false	"Fecha desde YYYY-MM-DD"
//	@Param		to		query		string					false	"Fecha hasta YYYY-MM-DD"
//	@Success	200		{object}	map[string]interface{}	"data: []CareLog"
//	@Router		/api/v1/care-logs [get]
func (h *Handler) ListLogs(c *gin.Context) {
	var from, to *time.Time
	if raw := c.Query("from"); raw != "" {
		parsed, err := time.Parse("2006-01-02", raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "fecha from inválida"})
			return
		}
		from = &parsed
	}
	if raw := c.Query("to"); raw != "" {
		parsed, err := time.Parse("2006-01-02", raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "fecha to inválida"})
			return
		}
		to = &parsed
	}
	logs, err := h.repo.ListLogs(c.Request.Context(), ownerID(c), c.Query("pet_id"), from, to)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener historial de rutina"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": logs})
}

// CreateLog maneja POST /api/v1/care-logs
//
//	@Summary	Registrar cumplimiento de tarea
//	@Description	Marca una tarea de rutina como hecha u omitida.
//	@Tags		care
//	@Accept		json
//	@Produce	json
//	@Security	CookieAuth
//	@Param		log	body		LogPayload				true	"Datos del registro"
//	@Success	201	{object}	map[string]interface{}	"data: CareLog"
//	@Failure	400	{object}	map[string]string		"registro inválido"
//	@Failure	409	{object}	map[string]string		"registro ya existente"
//	@Router		/api/v1/care-logs [post]
func (h *Handler) CreateLog(c *gin.Context) {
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
	log, err := h.repo.CreateLog(c.Request.Context(), ownerID(c), payload, time.Now().UTC())
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "tarea no encontrada"})
		return
	}
	if errors.Is(err, ErrAlreadyLogged) {
		c.JSON(http.StatusConflict, gin.H{"error": "esta tarea ya fue registrada"})
		return
	}
	if errors.Is(err, ErrInvalid) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "el registro no corresponde a un horario programado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al registrar tarea"})
		return
	}
	c.Header("Location", "/api/v1/care-logs/"+log.ID)
	c.JSON(http.StatusCreated, gin.H{"data": log})
}

// DeleteLog maneja DELETE /api/v1/care-logs/:id
//
//	@Summary	Deshacer registro de rutina
//	@Description	Elimina un registro de cumplimiento para corregir su estado.
//	@Tags		care
//	@Produce	json
//	@Security	CookieAuth
//	@Param		id	path		string					true	"ID del registro"
//	@Success	200	{object}	map[string]string		"mensaje de confirmación"
//	@Failure	404	{object}	map[string]string		"no encontrado"
//	@Router		/api/v1/care-logs/{id} [delete]
func (h *Handler) DeleteLog(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	err := h.repo.DeleteLog(c.Request.Context(), id, ownerID(c))
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "registro no encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al eliminar registro"})
		return
	}
	c.Status(http.StatusNoContent)
}
