export interface PasswordCheck {
  ok: boolean
  errors: string[]
}

export function validatePassword(password: string): PasswordCheck {
  const errors: string[] = []
  if (password.length < 8) errors.push('minLength')
  if (password.length > 128) errors.push('maxLength')
  if (!/[a-z]/.test(password)) errors.push('lowercase')
  if (!/[A-Z]/.test(password)) errors.push('uppercase')
  if (!/[0-9]/.test(password)) errors.push('number')
  if (password !== password.trim()) errors.push('trim')
  return { ok: errors.length === 0, errors }
}

export function passwordStrength(password: string): 'weak' | 'fair' | 'strong' {
  const { errors } = validatePassword(password)
  if (errors.length >= 3) return 'weak'
  if (errors.length > 0) return 'fair'
  if (password.length >= 12) return 'strong'
  return 'fair'
}
