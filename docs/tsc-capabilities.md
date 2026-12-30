# What the TypeScript compiler can do (7.1.2)

Date: 2026-12-26. **P** = run here; **D** = official docs or announcement posts.

## Options that matter to a strict language

| Option | Effect | Use |
|---|---|---|
| `strict` (default on since 6.0) | null checks, implicit `any`, strict function types | on |
| `noLib` | no built-in declarations; we supply `Array`, `Object`, ... (P) | **the basis of our language** |
| `noUnusedLocals` | an unread binding is an error (P) | on: values cannot be silently dropped |
| `noImplicitReturns`, `noUncheckedIndexedAccess`, `exactOptionalPropertyTypes` | close gaps around `undefined` | on |
| `allowUnreachableCode: false`, `allowUnusedLabels: false` | dead code is an error, not a hint (P) | on |
| `noPropertyAccessFromIndexSignature` | `x.foo` on an open record is an error (P) | on |
| `isolatedDeclarations` | exports need written types (TS9007, TS9013) (P); needs `declaration` | candidate: native "declare your types" rule for exports |
| `erasableSyntaxOnly` | rejects `enum`, namespaces, parameter properties (D) | redundant: our allow-list already refuses them |
| `skipLibCheck` | **hides errors in `.d.ts` files** (P) | never: our library is `.d.ts` |
| `noCheck` | turns type checking off (P) | never |
| `moduleDetection: force` | every file is a module | on |
| `types: []` (default since 6.0) | no ambient packages (D) | on |

`@ts-ignore`, `@ts-expect-error` and `@ts-nocheck` cannot be switched off by any option, so our checker refuses them (P).

## Extension points

| Mechanism | What it allows | Status |
|---|---|---|
| **Content mappers** (7.1) | a program claims a file extension and returns virtual TypeScript plus position mappings; can report its own diagnostics (parse errors, option errors) shown in the editor; JSON-RPC over stdio, any language inside an npm package; needs `--runExternalCode` and a trusted workspace (D) | promising: our own file extension, and our errors in the editor. Semantic errors are not the intended use of its diagnostics (D). Not built |
| **API** (`typescript/sync`, `typescript/async`, `typescript/ast`) | programs, checker queries, diagnostics, in-memory file systems, printing, emit (D) | we drive the same server from Go (P) |
| Language-service plugins | not stated as supported in 7.x (D) | do not rely on them |
| Custom transformers | not mentioned (D) | do not rely on them |
| `jsxImportSource` | a library defines what JSX means and how it type-checks (D) | unused |
| `libReplacement`, `typeRoots`, `paths` | swap or redirect declarations (D) | unused |

## Running it

- Checking is parallel: `--checkers N` (default 4), `--builders N` with `--build`, `--singleThreaded` (D).
- `--extendedDiagnostics`, `--generateTrace`, `--explainFiles` show where type-level code costs time (D; `extendedDiagnostics` P).
- `--incremental`, `--build` and project references cache work between runs (D).
- `stableTypeOrdering` is always on in 7.0, so printed types are deterministic (D).

## Every option

General: `all build checkers help ignoreConfig init listFilesOnly locale pprofDir project quiet runExternalCode showConfig singleThreaded version watch`
Modules: `allowArbitraryExtensions allowImportingTsExtensions allowUmdGlobalAccess customConditions disableDynamicImportExtensionRewriting module moduleResolution moduleSuffixes noResolve noUncheckedSideEffectImports paths resolveJsonModule resolvePackageJsonExports resolvePackageJsonImports rewriteRelativeImportExtensions rootDir rootDirs typeRoots types`
JavaScript and interop: `allowJs checkJs maxNodeModuleJsDepth allowSyntheticDefaultImports erasableSyntaxOnly esModuleInterop forceConsistentCasingInFileNames isolatedDeclarations isolatedModules preserveSymlinks verbatimModuleSyntax`
Type checking: `allowUnreachableCode allowUnusedLabels alwaysStrict deduplicatePackages exactOptionalPropertyTypes noFallthroughCasesInSwitch noImplicitAny noImplicitOverride noImplicitReturns noImplicitThis noPropertyAccessFromIndexSignature noUncheckedIndexedAccess noUnusedLocals noUnusedParameters stableTypeOrdering strict strictBindCallApply strictBuiltinIteratorReturn strictFunctionTypes strictNullChecks strictPropertyInitialization useUnknownInCatchVariables`
Projects and watch: `assumeChangesOnlyAffectDirectDependencies composite disableReferencedProjectLoad disableSolutionSearching disableSourceOfProjectReferenceRedirect incremental tsBuildInfoFile`
Emit: `declaration declarationDir declarationMap downlevelIteration emitBOM emitDeclarationOnly importHelpers inlineSourceMap inlineSources mapRoot newLine noEmit noEmitHelpers noEmitOnError outDir outFile preserveConstEnums removeComments sourceMap sourceRoot stripInternal`
Diagnostics and editor: `diagnostics explainFiles extendedDiagnostics generateCpuProfile generateTrace listEmittedFiles listFiles noCheck traceResolution disableSizeLimit plugins`
Language: `emitDecoratorMetadata experimentalDecorators jsx jsxFactory jsxFragmentFactory jsxImportSource lib libReplacement moduleDetection noLib reactNamespace target useDefineForClassFields`

The type system itself is covered in `typescript-types.md`.

## Sources

- https://devblogs.microsoft.com/typescript/announcing-typescript-7-1/ and .../announcing-typescript-7-0/
- https://www.typescriptlang.org/tsconfig
- https://www.typescriptlang.org/docs/handbook/content-mappers/introduction.html and .../implementation.html
