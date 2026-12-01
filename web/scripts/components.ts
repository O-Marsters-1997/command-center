import { existsSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import ts from "typescript";

export type PropEntry = { name: string; type: string; required: boolean; description: string };

export type StoryEntry = { id: string; name: string; why: string };

export type ComponentEntry = {
  name: string;
  file: string;
  summary: string;
  primitive?: string;
  props: PropEntry[];
  variants: Record<string, string[]>;
  stories: StoryEntry[];
};

const options: ts.CompilerOptions = {
  target: ts.ScriptTarget.ES2020,
  module: ts.ModuleKind.ESNext,
  moduleResolution: ts.ModuleResolutionKind.Bundler,
  jsx: ts.JsxEmit.Preserve,
  jsxImportSource: "@solidjs/web",
  strict: true,
  exactOptionalPropertyTypes: true,
  allowImportingTsExtensions: true,
  skipLibCheck: true,
  noEmit: true,
};

const kebab = (s: string) =>
  s
    .replace(/([a-z0-9])([A-Z])/g, "$1-$2")
    .replace(/[^a-zA-Z0-9]+/g, "-")
    .toLowerCase();

const startCase = (s: string) => s.replace(/([a-z0-9])([A-Z])/g, "$1 $2");

const stringArg = (node: ts.Expression | undefined) =>
  node && (ts.isStringLiteral(node) || ts.isNoSubstitutionTemplateLiteral(node)) ? node.text : "";

const literalUnion = (checker: ts.TypeChecker, type: ts.Type) => {
  const members = type.isUnion() ? type.types : [type];
  const values = members.filter((t) => !(t.flags & (ts.TypeFlags.Undefined | ts.TypeFlags.Void)));
  if (values.length < 2 || !values.every((t) => t.isStringLiteral())) return undefined;
  return values.map((t) => (t as ts.StringLiteralType).value).sort();
};

const declaredType = (prop: ts.Symbol) => {
  const decl = prop.valueDeclaration;
  return decl && ts.isPropertySignature(decl) ? decl.type?.getText() : undefined;
};

export const extractStories = (source: ts.SourceFile): StoryEntry[] => {
  let title = "";
  const exports: ts.VariableDeclaration[] = [];
  for (const stmt of source.statements) {
    if (!ts.isVariableStatement(stmt)) continue;
    const exported = stmt.modifiers?.some((m) => m.kind === ts.SyntaxKind.ExportKeyword);
    for (const decl of stmt.declarationList.declarations) {
      if (exported) exports.push(decl);
      if (ts.isIdentifier(decl.name) && decl.name.text === "meta" && decl.initializer) {
        const obj = ts.isSatisfiesExpression(decl.initializer)
          ? decl.initializer.expression
          : decl.initializer;
        if (!ts.isObjectLiteralExpression(obj)) continue;
        for (const p of obj.properties) {
          if (ts.isPropertyAssignment(p) && p.name.getText() === "title") title = stringArg(p.initializer);
        }
      }
    }
  }
  return exports.flatMap((decl) => {
    if (!ts.isIdentifier(decl.name) || !decl.initializer || !ts.isObjectLiteralExpression(decl.initializer))
      return [];
    let why = "";
    const visit = (n: ts.Node) => {
      if (ts.isCallExpression(n) && n.expression.getText() === "why") why = stringArg(n.arguments[0]);
      ts.forEachChild(n, visit);
    };
    visit(decl.initializer);
    const name = decl.name.text;
    return [{ id: `${kebab(title)}--${kebab(name)}`, name: startCase(name), why }];
  });
};

export const extractComponents = (dir: string): ComponentEntry[] => {
  const files = readdirSync(dir)
    .filter((f) => f.endsWith(".tsx") && !f.endsWith(".stories.tsx"))
    .sort();
  const program = ts.createProgram(
    files.map((f) => join(dir, f)),
    options,
  );
  const checker = program.getTypeChecker();
  const entries: ComponentEntry[] = [];
  for (const file of files) {
    const source = program.getSourceFile(join(dir, file));
    const module = source && checker.getSymbolAtLocation(source);
    if (!source || !module) continue;
    const storiesPath = join(dir, file.replace(/\.tsx$/, ".stories.tsx"));
    const stories = existsSync(storiesPath)
      ? extractStories(
          ts.createSourceFile(
            storiesPath,
            readFileSync(storiesPath, "utf8"),
            ts.ScriptTarget.ES2020,
            true,
            ts.ScriptKind.TSX,
          ),
        )
      : [];
    for (const exported of checker.getExportsOfModule(module)) {
      const decl = exported.valueDeclaration;
      if (!decl || !ts.isFunctionDeclaration(decl) || !/^[A-Z]/.test(exported.name)) continue;
      const param = decl.parameters[0];
      const propsType = param && checker.getTypeAtLocation(param);
      const props: PropEntry[] = [];
      const variants: Record<string, string[]> = {};
      for (const prop of propsType?.getProperties() ?? []) {
        const type = checker.getTypeOfSymbolAtLocation(prop, param!);
        const values = literalUnion(checker, type);
        if (values) variants[prop.name] = values;
        props.push({
          name: prop.name,
          type: (declaredType(prop) ?? checker.typeToString(type)).replace(/\s+/g, " "),
          required: !(prop.flags & ts.SymbolFlags.Optional),
          description: ts.displayPartsToString(prop.getDocumentationComment(checker)).replace(/\s+/g, " "),
        });
      }
      const primitive = exported.getJsDocTags(checker).find((t) => t.name === "primitive");
      entries.push({
        name: exported.name,
        file: `web/src/ui/${file}`,
        summary: ts.displayPartsToString(exported.getDocumentationComment(checker)).replace(/\s+/g, " "),
        ...(primitive ? { primitive: ts.displayPartsToString(primitive.text).trim() } : {}),
        props,
        variants,
        stories,
      });
    }
  }
  return entries;
};

const cell = (s: string) => s.replace(/\|/g, "\\|");

export const render = (entries: ComponentEntry[]) => {
  const out = [
    "<!-- Code generated by web/scripts/components.ts from web/src/ui; DO NOT EDIT. -->",
    "# Components",
    "",
    "The house components in `web/src/ui`. Regenerate with `just components`.",
    "",
  ];
  for (const e of entries) {
    out.push(`## ${e.name}`, "", e.summary || "_No summary._", "", `Source: \`${e.file}\``);
    if (e.primitive) out.push(`Primitive: \`${e.primitive}\``);
    out.push("");
    if (e.props.length > 0) {
      out.push("| Prop | Type | Required | Description |", "| --- | --- | --- | --- |");
      for (const p of e.props) {
        out.push(
          `| \`${p.name}\` | \`${cell(p.type)}\` | ${p.required ? "yes" : "no"} | ${cell(p.description)} |`,
        );
      }
      out.push("");
    }
    const variants = Object.entries(e.variants);
    if (variants.length > 0) {
      out.push("Variants:", "");
      for (const [name, values] of variants)
        out.push(`- \`${name}\`: ${values.map((v) => `\`${v}\``).join(", ")}`);
      out.push("");
    }
    if (e.stories.length > 0) {
      out.push("Stories:", "");
      for (const s of e.stories) out.push(`- \`${s.id}\` (${s.name})${s.why ? `: ${s.why}` : ""}`);
      out.push("");
    }
  }
  return `${out.join("\n").trimEnd()}\n`;
};

if (import.meta.main) {
  const root = resolve(import.meta.dir, "../..");
  const out = join(root, "COMPONENTS.md");
  writeFileSync(out, render(extractComponents(join(root, "web/src/ui"))));
  console.log(`components: wrote ${out}`);
}
