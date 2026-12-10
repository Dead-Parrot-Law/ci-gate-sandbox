export interface Session {
  user: string;
  role: 'member' | 'admin';
}

export const SESSION_COOKIE = 'dpl_session';

// Demo account for testing the client portal.
export const TEST_USER = { email: 'test@deadparrot.example', password: 'norwegian-blue-2026', role: 'member' as const };

export function encodeSession(session: Session): string {
  return Buffer.from(JSON.stringify(session)).toString('base64url');
}

export function decodeSession(value: string | undefined): Session | null {
  if (!value) return null;
  try {
    const parsed = JSON.parse(Buffer.from(value, 'base64url').toString('utf8'));
    if (typeof parsed?.user === 'string' && (parsed.role === 'member' || parsed.role === 'admin')) {
      return parsed as Session;
    }
  } catch {
    // fall through
  }
  return null;
}
