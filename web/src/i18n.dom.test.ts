import { afterEach, describe, expect, it } from 'vitest';

import { i18n, preferredLocale, setLocale } from '@/i18n';

describe('setLocale', () => {
  afterEach(() => {
    i18n.global.locale.value = 'en';
    document.documentElement.lang = 'en';
  });

  it('switches to a supported language', () => {
    setLocale('de');

    expect(i18n.global.locale.value).toBe('de');
    expect(document.documentElement.lang).toBe('de');
  });

  it('keeps the locale for an unsupported language', () => {
    setLocale('fr');

    expect(i18n.global.locale.value).toBe('en');
    expect(document.documentElement.lang).toBe('en');
  });
});

describe('preferredLocale', () => {
  it('returns the first preferred language the app has translations for', () => {
    const locale = preferredLocale(['fr-FR', 'de-AT', 'en-US']);

    expect(locale).toBe('de');
  });

  it('falls back to English without a supported language', () => {
    const locale = preferredLocale(['fr-FR']);

    expect(locale).toBe('en');
  });
});
