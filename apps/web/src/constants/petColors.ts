/**
 * Paleta y utilidades para representar el color de una mascota.
 * El campo en backend sigue siendo texto libre; estas helpers permiten
 * mostrar swatches para colores conocidos y sugerirlos en el formulario.
 */

export interface PetColorPreset {
  value: string
  swatch: string
}

export const PET_COLOR_PRESETS: PetColorPreset[] = [
  { value: 'Negro', swatch: '#242422' },
  { value: 'Blanco', swatch: '#f7f5f0' },
  { value: 'Gris', swatch: '#9aa1a9' },
  { value: 'Marrón', swatch: '#8b5e3c' },
  { value: 'Café', swatch: '#6f4a2f' },
  { value: 'Dorado', swatch: '#d9b04c' },
  { value: 'Crema', swatch: '#eadfc7' },
  { value: 'Naranja', swatch: '#d9822b' },
  { value: 'Atigrado', swatch: 'repeating-linear-gradient(135deg, #b58b5b 0 3px, #6b4a2f 3px 6px)' },
  { value: 'Verde', swatch: '#5b8f6b' },
  { value: 'Azul', swatch: '#5a82b0' },
]

function normalize(value: string): string {
  return value
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
    .trim()
}

function parseTokens(value?: string | null): string[] {
  if (!value) return []
  return value
    .split(/,\s*|\s+y\s+/i)
    .map((token) => token.trim())
    .filter(Boolean)
}

/** Devuelve los swatches reconocidos dentro del texto de color. */
export function getPetColorSwatches(value?: string | null): PetColorPreset[] {
  if (!value) return []
  const normalizedText = normalize(value)
  return PET_COLOR_PRESETS.filter((preset) =>
    normalizedText.includes(normalize(preset.value)),
  ).slice(0, 4)
}

export function isColorSelected(current: string | null | undefined, value: string): boolean {
  const target = normalize(value)
  return parseTokens(current).some((token) => normalize(token) === target)
}

export function toggleColorValue(current: string | null | undefined, value: string): string {
  const tokens = parseTokens(current)
  const target = normalize(value)
  const index = tokens.findIndex((token) => normalize(token) === target)
  if (index >= 0) {
    tokens.splice(index, 1)
  } else {
    tokens.push(value)
  }
  return tokens.join(', ')
}
