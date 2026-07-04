import { login, logout } from '../auth/login';
import { validateSession } from '../auth/session';

describe('auth', () => {
  it('logs in', () => {
    expect(login('u', 'p')).toBeDefined();
  });
  it('logs out', () => {
    logout('u');
    validateSession('u');
  });
});
