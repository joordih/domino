import { UserId } from '@shared/types';

const sessions = new Map<string, UserId>();

export function validateSession(user: string): boolean {
  return sessions.has(user);
}

export function createSession(user: string, id: UserId): void {
  sessions.set(user, id);
}
