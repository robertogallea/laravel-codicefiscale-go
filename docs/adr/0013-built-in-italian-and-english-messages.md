# Validation messages ship in English and Italian, selected by env, with overrides in code, because the framework has no i18n

Laravel for Go (0.1, December 2026) has no translation mechanism. Its rule messages are plain template strings with `:attribute` placeholders. PHP ADR-0010 gives one message per validation failure in English and Italian, and Italian messages are a main reason Italian apps use the package. The adapter therefore ships both message sets itself. The `CODICEFISCALE_LOCALE` env variable selects the locale (default `en`), and a rule can take its own locale, which overrides the env value for that rule's messages. Any single message can be overridden per key through package options set in code, since the framework has no config files; an override wins over the built-in text. Message keys are the same as PHP's (with `birth_place_not_attributable` per ADR-0015, and `mismatch` for the matching rules), so they can move to framework i18n once it exists. Since the framework has no request locale, an app that offers both languages validates with one input type per language.

## Considered Options

- **A third-party localization package**: the framework's own approach is still undecided, and a dependency picked now would likely be replaced.
- **English only, with overrides**: every Italian app would have to write the same messages.
- **Config files for message overrides**: the framework has none, and adding a file format to the package for this alone is not worth it.
