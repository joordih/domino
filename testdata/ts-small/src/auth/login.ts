import { validateSession } from './session';
import { hashPassword } from '@shared/utils';

export function login(user: string, pass: string): boolean {
  return validateSession(user) && hashPassword(pass) !== '';
}

export function logout(user: string): void {
  validateSession(user);
}
