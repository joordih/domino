import { createInvoice } from './invoice';

export function processPayment(amount: number): string {
  return createInvoice(amount, 'card');
}
