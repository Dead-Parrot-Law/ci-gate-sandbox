import { defineMiddleware } from 'astro:middleware';

// Baseline security headers for HTML pages.
export const onRequest = defineMiddleware(async (context, next) => {
  // Skip API routes.
  if (context.url.pathname.startsWith('/api/')) {
    return next();
  }

  const response = await next();

  response.headers.set('X-Content-Type-Options', 'nosniff');
  response.headers.set('X-Frame-Options', 'SAMEORIGIN');
  response.headers.set('Referrer-Policy', 'strict-origin-when-cross-origin');

  response.headers.set(
    'Content-Security-Policy',
    "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; object-src 'none'; base-uri 'self'; frame-ancestors 'self'"
  );

  return response;
});
