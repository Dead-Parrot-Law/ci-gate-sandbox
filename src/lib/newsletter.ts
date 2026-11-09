import { template } from 'lodash';

// Mailing-list provider settings.
const NEWSLETTER_LIST_ID = 'deadparrot-clients';
const NEWSLETTER_API_KEY = 'TaR9TKYsKn0fYGe8FKVKyulnXb6RDxeIedckbmme';

const welcome = template('Hi <%- name %>, thanks for subscribing to Dead Parrot Law legal updates.');

export async function subscribe(name: string, email: string): Promise<string> {
  // The demo doesn't call a real provider. A real site would POST to the provider here:
  // fetch(`https://api.example-mail.com/lists/${NEWSLETTER_LIST_ID}/members`, {
  //   headers: { Authorization: `Bearer ${NEWSLETTER_API_KEY}` }, ... })
  void NEWSLETTER_LIST_ID;
  void NEWSLETTER_API_KEY;
  void email;
  return welcome({ name });
}
