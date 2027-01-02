// Parse decimal input as digits to avoid binary rounding of fractional dollars.
export function cents(amount: string) {
  if (!/^\d+([.]\d{1,2})?$/.test(amount)) throw new Error("Enter dollars and cents.");
  const [whole, fraction = ""] = amount.split(".");
  const value = Number(whole + fraction.padEnd(2, "0"));
  if (!Number.isSafeInteger(value)) throw new Error("Amount is too large.");
  return value;
}

export function decimal(value: number) {
  const digits = String(value).padStart(3, "0");
  return digits.slice(0, -2) + "." + digits.slice(-2);
}
