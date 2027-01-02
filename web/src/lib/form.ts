export function textField(fields: FormData, name: string) {
  const value = fields.get(name);
  return typeof value === "string" ? value.trim() : "";
}
