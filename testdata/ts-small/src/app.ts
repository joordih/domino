import { login } from './auth/login';
import { processPayment } from './billing/payment';
import { formatDate } from '@shared/utils';

export function bootstrap(): void {
  login('admin', 'secret');
  processPayment(100);
  formatDate(new Date());
}
