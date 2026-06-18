export function asArray<T>(data: T[] | null | undefined): T[] {
  return Array.isArray(data) ? data : []
}
