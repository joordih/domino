import { PaymentMethod } from '@shared/types';
import { formatCurrency } from '@shared/utils';

export function createInvoice(amount: number, method: PaymentMethod): string {
  return formatCurrency(amount) + ' via ' + method;
}
