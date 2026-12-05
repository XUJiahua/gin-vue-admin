export function projectsPath(tenant, id) {
  const base = `/starter/tenants/${encodeURIComponent(tenant)}/projects`
  return id ? `${base}/${encodeURIComponent(id)}` : base
}
