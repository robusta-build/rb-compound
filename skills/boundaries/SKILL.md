---
name: boundaries
description: Notation and guardrails for describing APIs in a technical document (architecture note, spec, design doc, user story). Names the boundaries between apps, modules and packages with precise terms, opens with a LikeC4 overview figure, then gives one definition per boundary created, modified or deleted, each API shown as types, interfaces and client code. Imposes no mapping between a document and a code granularity. Used by the Compound framework.
---

# boundaries — describe the boundaries a document crosses

AI-written code drifts into spaghetti when nobody names the boundaries before the code exists. This skill makes a document name them, with precise words and one shape, at whatever scope the document covers.

The skill writes nothing on its own: it shapes a section of the document being written.

## Vocabulary

- project: the system we want to build, contains the git repository, father of all files (app, modules, ...)
- app — has its own build manifest (`package.json`, `pom.xml`), is run, nothing depends on it.
- module — has its own build manifest, apps or modules depend on it.
- package — a directory inside an app or a module, around one responsibility.
- API — everything client code may depend on; qualified by kind: library, CLI, HTTP, MCP.
- client code — code outside an app, module or package, using only its API.
- internal code — everything that is not the API.
- interface — the Java/TypeScript keyword, never a synonym for API.

`component` is not used: it means too many things.

## No fixed structure

A document talks about the boundaries it crosses: two apps, two modules, or one function of one package. No document type is bound to a code granularity.

## Overview figure

The figure is one fenced `likec4` block inside the document, never ASCII, never a `.c4` file, with no `views` block. The rules of the `schematic` skill (80 columns) do not apply to it.

Canonical sample:

```likec4
specification {
  element app
  element module
  element package
  element external
  tag new
  tag modified
  tag deleted
}
model {
  cli = app {
    #modified
  }
  web = app
  race-history = module {
    #new
  }
  core = module {
    #modified
  }
  legacy-stats = module {
    #deleted
  }
  fia = external 'FIA results API'
  cli -> race-history 'library'
  cli -> legacy-stats 'library'
  web -> core 'library'
  race-history -> core 'library'
  core -> fia 'HTTP'
}
```

- Elements are of kind `app`, `module` or `package`; `external` is a client or an API outside the project (a human at a CLI, a third-party HTTP API), always untagged, its title the real name.
- A changed element carries the tag `#new`, `#modified` or `#deleted`. An untagged element is unchanged, drawn only to read an arrow.
- An element's id is its real name in the code. When that name is not a LikeC4 identifier (dots, slashes), the id is camelCase and the title carries the real name.
- An arrow goes from client code to the API it uses, titled with the API kind: `library`, `CLI`, `HTTP` or `MCP`.
- One zoom per figure: apps and modules, or the packages of one app or module, never both. No loop, nothing points into an app.
- The figure opens the section when at least one arrow reaches a changed element; otherwise the section is the definitions alone. A function of one package with no relation to draw is a definition the figure omits, not a Gap.
- In an epic, each tagged element names the stories that change it in its description, on the line after its tag: `description 'race-results, last-race-run'`.
- The figure summarises the definitions and never replaces them: a name or an arrow absent from the definitions is not in the figure. When they diverge, the definitions win.
- A document written before this format keeps its ASCII figure until a run changes its `## Boundaries` section; that run rewrites the figure in LikeC4.

## Definitions

One bullet per boundary created, modified or deleted, its fences unindented below it at the zoom chosen:

```md
- <kind> API of <app|module|package> `<name>` — new | modified | deleted
```

- A package is located by its app or module when ambiguous: `package invoices in module billing`.
- Client code is named on the next line when it matters: `Client code: module orders`.
- A read-only boundary (client code of an unchanged API) is never a definition.
- A deleted boundary is drawn tagged `#deleted`; its head line ends with `: <reason>` and it carries no TS block.
- A document that touches no API is one line saying so, with no figure and no definition.

Deleted and HTTP examples, a story section written after the change:

````md
- library API of module `legacy-stats` — deleted: last-race-run replaces it
- HTTP API of module `core` — modified

```
GET /races/{id}/results   200 RaceResult[] | 404
```
````

## Two zooms

Each definition picks its zoom. An overview tends to sketch, a spec to full. This is a default, not a rule.

- sketch: types with no attributes, then interfaces with signatures
- full: types with main attributes, then interfaces with signatures, then client code.

Sketch:

````md
- library API of module `billing` — modified

```ts
type Invoice, User

interface InvoiceReader {
  /** empty when the order has no invoice yet */
  async byOrder(orderId: string, user:User): Promise<Invoice[]>;
}
```
````


Full:

````md
- library API of package `invoices` in module `billing` — new

Types:

```ts
type User; // already known
type Invoice = {
  id: string;
  orderId: string;
  total: Money;
  // …
};
```

Interfaces:

```ts
interface InvoiceReader {
  /** empty when the order has no invoice yet */
  async byOrder(orderId: string, user:User): Promise<Invoice[]>;
}
```

Client code, in module `orders`:

```ts
import { invoiceReader } from 'billing';

user : User = userManager.connect()
const invoices = await invoiceReader.byOrder(order.id, user);
```
````

## PseudoCode

Pseudo code, valid for every language, written in TypeScript.

## Sketch limitation

When using the sketch, use only type, enum, interface and a minimal of keyword;
When not mandatory, no `class`, only `interfaces`.
Never ever `abstract`, `readonly`, that are to sophisticated keywords.

## Types

- A type carries data only: fields, no function. `record` in Java.
- At most 5 fields, hard limit: the identity and the fields the API decision rests on. The rest is written `// …`.
- A type the document does not change is cited by name, not redeclared.
- No `export`, no `readonly`: the code decides them.

## Interfaces

- An interface carries functions only: signatures, no data field, no body.
- The implementation satisfies the interface (`const reader: InvoiceReader`, `class … implements InvoiceReader`). A function exported outside an interface is internal code.
- A one-line comment per method when the name does not tell the contract.

## Client code

- At most 10 lines, showing a real call from the client code named in the definition.
- Its imports reach the entry point of the app, module or package (`index.ts`, the `exports` of `package.json`), never an internal file. That import line is the test of the boundary.

## Other kinds

A CLI, HTTP or MCP API has no type/interface split. It is written as its signature:

- CLI: the invocation, the exit codes, the stdout format.
- HTTP: method, path, body, statuses.
- MCP: tool name, input, output.

## Guardrails

- Real names from the code when they already exist.
- Dependencies go one way, no cycle; nothing depends on an app. The figure makes both visible: an arrow pointing into an app, or a loop, is a design defect, not a drawing one.
- No body, no internal code, no private helper, at any zoom.
- A boundary LikeC4 cannot express is a Gap in the `open-question` format and the figure omits it, not guessed.

## In Compound

Loaded by epicman, storyman and designman, which write it in a `## Boundaries` section; tddman and codebot implement from it. The terms are registered in `ubiquitous-language.md`, which wins if the two diverge. An undrawable boundary becomes a Gap in the `open-question` format.
