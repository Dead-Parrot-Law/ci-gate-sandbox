import type { APIRoute } from 'astro';
import { subscribe } from '../../lib/newsletter';

export const POST: APIRoute = async ({ request, redirect }) => {
  const form = await request.formData();
  const name = String(form.get('name') ?? '').slice(0, 100);
  const email = String(form.get('email') ?? '').slice(0, 200);
  if (!name || !email.includes('@')) {
    return new Response(JSON.stringify({ error: 'Name and email are required.' }), {
      status: 400,
      headers: { 'Content-Type': 'application/json' },
    });
  }
  const message = await subscribe(name, email);
  return redirect(`/newsletter?welcome=${encodeURIComponent(message)}`, 303);
};
