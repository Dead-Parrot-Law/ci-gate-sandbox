const articles = [
  { title: 'Returning goods that are not as described', href: '/' },
  { title: 'New clients: how to get started', href: '/contact' },
  { title: 'Meet the team', href: '/about' },
  { title: 'Monthly legal updates', href: '/newsletter' },
];

const params = new URLSearchParams(window.location.search);
const query = params.get('q') ?? '';
const results = document.querySelector<HTMLElement>('#results');
const input = document.querySelector<HTMLInputElement>('#q');

if (input) input.value = query;

if (results && query) {
  const matches = articles.filter((a) => a.title.toLowerCase().includes(query.toLowerCase()));
  if (matches.length === 0) {
    results.innerHTML = `<p>No results for <strong>${query}</strong>.</p>`;
  } else {
    results.innerHTML = matches.map((a) => `<li><a href="${a.href}">${a.title}</a></li>`).join('');
  }
}
