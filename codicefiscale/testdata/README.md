# Test data

`golden/` is the golden corpus (ADR-0009): `structural.json`, `domain.json` and the PHP `fixtures/` the domain cases are built from.

It is exported from the PHP package `robertogallea/laravel-codicefiscale` 3.3.0 at commit `a66afc919befbb6b8e5a038d39ee76759959687c` (see each file's `header`), by `tools/golden-corpus/export.php` in the PHP repository, and copied here unchanged.

Never edit these files by hand. To change what parity means, regenerate them from PHP and copy the result over.
