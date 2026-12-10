import type { APIRoute } from 'astro';
import { encodeSession, SESSION_COOKIE, TEST_USER } from '../../lib/session';

export const POST: APIRoute = async ({ request, cookies, redirect }) => {
  const form = await request.formData();
  const email = String(form.get('email') ?? '');
  const password = String(form.get('password') ?? '');

  if (email !== TEST_USER.email || password !== TEST_USER.password) {
    return redirect('/login?error=1', 303);
  }

  cookies.set(SESSION_COOKIE, encodeSession({ user: email, role: TEST_USER.role }), {
    path: '/',
    maxAge: Number(process.env.SESSION_MAX_AGE ?? 86400),
  });
  return redirect('/portal', 303);
};
