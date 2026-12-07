# Third-Party Notices & Licensing

## ConTeXt Studio License

ConTeXt Studio's application source code, web interface, CLI, and MCP server are licensed under the **Apache License, Version 2.0** (see [LICENSE](LICENSE)).

---

## External Runtime Prerequisite: ConTeXt LMTX / LuaMetaTeX (GPLv3)

ConTeXt LMTX and LuaMetaTeX are separate, independent typesetting programs created by **Pragma ADE / Hans Hagen & Wolfgang Schuster** and distributed under the **GNU General Public License v3.0 (GPLv3)**.

- **Default release binaries and the default OCI image (`studio`) contain zero GPL code.**
- ConTeXt Studio never links against ConTeXt or LuaMetaTeX; it invokes `context` / `mtxrun` strictly as a separate isolated process across a filesystem boundary (`docs/foundation/009-licensing.md`).
- When using `context-studio setup --install-lmtx`, the in-app **Download & set up ConTeXt LMTX** assistant, or the optional aggregate container target (`studio-with-compiler`), ConTeXt LMTX is downloaded from Pragma ADE's official distribution mirrors as an independent external tool:
  - Official distribution: https://lmtx.pragma-ade.nl/install-lmtx/
  - Upstream engine source: https://github.com/contextgarden/luametatex
  - License terms: https://www.gnu.org/licenses/gpl-3.0.txt

---

## ConTeXt-AdvancedKit Patterns (MIT)

`web/src/persianPreset.ts` adapts font features, typeface/fallback patterns and direction configuration from [seyalco/ConTeXt-AdvancedKit](https://github.com/seyalco/ConTeXt-AdvancedKit), inspected at `3340fd264e66021b63ac61625f79258a4ca38f1c`.

Font binaries are not bundled with ConTeXt Studio. User-uploaded fonts and other assets retain their own licenses; preserve appropriate notices when distributing exported projects.

Upstream MIT License notice:

```text
MIT License

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```
