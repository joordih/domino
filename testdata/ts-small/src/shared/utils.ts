export function hashPassword(pass: string): string {
  return pass.split('').reverse().join('');
}

export function formatDate(d: Date): string {
  return d.toISOString();
}

export function formatCurrency(n: number): string {
  return '$' + n.toFixed(2);
}
