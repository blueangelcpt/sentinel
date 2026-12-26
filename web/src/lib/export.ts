/** Saves a file. Uses the host's save dialog when Sentinel is embedded in a sandboxed frame. */
interface Host { use(name: 'downloads'): Promise<{ save(f: { filename: string; data: Blob }): Promise<unknown> } | null> }
export async function saveFile(filename: string, data: Blob): Promise<boolean> {
  const host = (window as unknown as { claude?: Host }).claude
  if (host?.use) {
    const d = await host.use('downloads').catch(() => null)
    if (d) { try { await d.save({ filename, data }); return true } catch { return false } }
  }
  const a = document.createElement('a')
  a.href = URL.createObjectURL(data); a.download = filename
  document.body.append(a); a.click(); a.remove()
  setTimeout(() => URL.revokeObjectURL(a.href), 10_000)
  return true
}
const q = (v: string | number | null) => (v === null ? '' : typeof v === 'number' ? String(v) : /[",\n]/.test(v) || /^[=+@-]/.test(v) ? `"${(/^[=+@-]/.test(v) ? "'" : '') + v.replace(/"/g, '""')}"` : v)
export const toCsv = (rows: (string | number | null)[][]) => new Blob([rows.map((r) => r.map(q).join(',')).join('\r\n')], { type: 'text/csv' })
