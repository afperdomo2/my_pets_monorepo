# Revisión de índices — PostgreSQL

Índices compuestos agregados vía GORM AutoMigrate para cubrir los listados más frecuentes
(filtros por usuario/mascota y orden por fecha):

| Tabla | Índice compuesto | Consultas cubiertas |
|---|---|---|
| `pets` | `(user_id, created_at)` | listado paginado de mascotas por usuario |
| `health_records` | `(pet_id, category, created_at)` | vacunas/desparasitaciones por mascota |
| `expenses` | `(user_id, date)` | resumen y listado de gastos por rango |
| `appointments` | `(user_id, starts_at)` | próximas citas y calendario |
| `weight_entries` | `(pet_id, measured_at)` | gráfica e historial de peso |
| `care_logs` | `(user_id, scheduled_date)` | rutina diaria e historial |
| `medication_logs` | `(user_id, scheduled_date)` | agenda de tomas |

## Cómo revisar una consulta lenta

```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT * FROM expenses
WHERE user_id = '<uuid>' AND date BETWEEN '2026-01-01' AND '2026-01-31'
ORDER BY date DESC;
```

Criterios:
- Buscar `Seq Scan` sobre tablas grandes con filtros por usuario/fecha.
- Verificar que aparezcan los índices compuestos anteriores (`Index Scan` / `Bitmap Index Scan`).
- Repetir el `EXPLAIN ANALYZE` después de cambios de esquema y registrar el antes/después en el PR.
