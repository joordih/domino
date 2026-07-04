import { createInvoice } from '../billing/invoice';
import { processPayment } from '../billing/payment';

describe('billing', () => {
  it('creates invoice', () => {
    expect(createInvoice(10, 'card')).toContain('$');
  });
  it('processes payment', () => {
    expect(processPayment(50)).toBeDefined();
  });
});
