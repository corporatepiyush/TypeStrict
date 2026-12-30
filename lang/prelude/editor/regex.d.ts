// A regular expression read by `tsc` itself, one character at a time: what is wrong with it is an
// error in the editor, and its named groups are fields with their types. Where this reading cannot
// be sure what the compiler will make of a group, the field is left untyped rather than guessed.

// one named group, as text `name:number:optional`: a text is not worked out again at each step,
// which an object would be, and the steps would run out
type RxGroup = `${string}:${"yes" | "no" | "unsure"}:${"always" | "maybe"}`;
type RxName<G extends RxGroup> = G extends `${infer N}:${string}` ? N : never;
// one open group: name, whether its text is digits so far, whether it holds `|`, whether this
// branch and the branches before it can match nothing, and the named groups read inside it
type RxFrame = [name: string, digits: RxDigits, alt: boolean, branch: boolean, before: boolean, groups: RxGroup];
type RxDigits = "none" | "yes" | "no" | "unsure";
type RxTop = [name: "", digits: "none", alt: false, branch: true, before: false, groups: never];
type RxFail<M extends string> = { error: M };

type RxDigit = "0" | "1" | "2" | "3" | "4" | "5" | "6" | "7" | "8" | "9";
type RxIsCount<S extends string, Seen = false> = S extends "" ? Seen
  : S extends `${infer H}${infer T}` ? (H extends RxDigit ? RxIsCount<T, true> : false) : false;
type RxOr<A extends boolean, B extends boolean> = [A, B] extends [false, false] ? false : true;
type RxAnd<A extends boolean, B extends boolean> = [A, B] extends [true, true] ? true : false;
type RxJoin<A extends RxDigits, B extends RxDigits> =
  A extends "no" ? "no" : B extends "no" ? "no" : A extends "unsure" ? "unsure" : B extends "unsure" ? "unsure" : "yes";

// `{n}`, `{n,}` and `{n,m}` as [may be none, may be many]; other braces are ordinary text
type RxCount<C extends string> =
  C extends `${infer A},${infer B}`
    ? RxIsCount<A> extends true
      ? B extends "" ? [A extends "0" ? true : false, true]
        : RxIsCount<B> extends true ? [A extends "0" ? true : false, B extends "0" | "1" ? false : true] : never
      : never
    : RxIsCount<C> extends true ? [C extends "0" ? true : false, C extends "0" | "1" ? false : true] : never;
// the repetition that starts `S`: [may be none, may be many, what follows, written lazy]
type RxQuant<S extends string> =
  S extends `*${infer R}` ? RxLazy<true, true, R>
  : S extends `+${infer R}` ? RxLazy<false, true, R>
  : S extends `?${infer R}` ? RxLazy<true, false, R>
  : S extends `{${infer C}}${infer R}`
    ? [RxCount<C>] extends [never] ? [false, false, S, false]
      : RxCount<C> extends [infer Z extends boolean, infer M extends boolean] ? RxLazy<Z, M, R> : [false, false, S, false]
    : [false, false, S, false];
type RxLazy<Z extends boolean, M extends boolean, R extends string> =
  R extends `?${infer T}` ? [Z, M, T, true] : [Z, M, R, false];

// what is inside `[...]`, and what follows it
type RxClass<S extends string, Body extends string = "", Start extends boolean = true> =
  S extends `\\${infer C}${infer R}` ? RxClass<R, `${Body}\\${C}`, false>
  : S extends `^${infer R}` ? RxClass<R, `${Body}^`, Body extends "" ? true : false>
  : S extends `]${infer R}` ? (Start extends true ? RxClass<R, `${Body}]`, false> : [Body, R])
  : S extends `[:${infer N}:]${infer R}` ? RxClass<R, `${Body}[:${N}:]`, false>
  : S extends `${infer C}${infer R}` ? RxClass<R, `${Body}${C}`, false>
  : never;
type RxOnlyDigits<S extends string> = S extends "" ? true
  : S extends `\\d${infer T}` ? RxOnlyDigits<T>
  : S extends `${infer H}${infer T}` ? (H extends RxDigit | "-" ? RxOnlyDigits<T> : false) : false;
type RxClassDigits<B extends string> = B extends "0-9" | "\\d" ? "yes" : RxOnlyDigits<B> extends true ? "unsure" : "no";

type RxOptional<G extends RxGroup> = G extends `${infer N}:${infer K extends "yes" | "no" | "unsure"}:${string}` ? `${N}:${K}:maybe` : never;

// One step of the reading: `Stack` holds the groups around `Top`; `Seen` collects "anchor" and
// "lazy". It gives the next state, or the end.
type RxStep<S extends string, Stack extends RxFrame[], Top extends RxFrame, Seen extends string> =
  S extends "" ? Stack extends []
    ? { groups: Top[2] extends true ? RxOptional<Top[5]> : Top[5]; empty: RxOr<Top[3], Top[4]>; seen: Seen }
    : RxFail<"missing )">
  : S extends `\\Q${infer R}`
    ? R extends `${infer Q}\\E${infer T}`
      ? ["go", T, Stack, [Top[0], "no", Top[2], Q extends "" ? Top[3] : false, Top[4], Top[5]], Seen]
      : RxFail<"`\\Q` quotes up to `\\E`, which is missing">
  : S extends `\\${infer C}${infer R}`
    ? C extends Exclude<RxDigit, "0"> ? RxFail<"there are no back references: a match takes time linear in the text">
      : C extends "b" | "B" | "A" | "z" ? RxAtom<R, "no", true, Stack, Top, Seen | "anchor">
      : RxAtom<R, C extends "d" ? "yes" : "no", false, Stack, Top, Seen>
  : S extends `[${infer R}`
    ? [RxClass<R>] extends [never] ? RxFail<"missing closing ]">
      : RxClass<R> extends [infer B extends string, infer T extends string]
        ? RxAtom<T, RxClassDigits<B>, false, Stack, Top, Seen>
        : RxFail<"missing closing ]">
  : S extends `(?=${string}` | `(?!${string}` | `(?<=${string}` | `(?<!${string}`
    ? RxFail<"there is no look-ahead or look-behind: a match takes time linear in the text">
  : S extends `(?<${infer N}>${infer R}` ? ["go", R, [...Stack, Top], [N, "none", false, true, false, never], Seen]
  : S extends `(?P<${infer N}>${infer R}` ? ["go", R, [...Stack, Top], [N, "none", false, true, false, never], Seen]
  : S extends `(?:${infer R}` ? ["go", R, [...Stack, Top], ["", "none", false, true, false, never], Seen]
  : S extends `(?i)${infer R}` | `(?s)${infer R}` | `(?m)${infer R}` | `(?U)${infer R}` ? ["go", R, Stack, Top, Seen]
  : S extends `(?i:${infer R}` | `(?s:${infer R}` | `(?m:${infer R}` | `(?U:${infer R}`
    ? ["go", R, [...Stack, Top], ["", "none", false, true, false, never], Seen]
  : S extends `(${infer R}` ? ["go", R, [...Stack, Top], ["", "none", false, true, false, never], Seen]
  : S extends `)${infer R}` ? RxClose<R, Stack, Top, Seen>
  : S extends `|${infer R}` ? ["go", R, Stack, [Top[0], Top[1] extends "no" ? "no" : "unsure", true, true, RxOr<Top[3], Top[4]>, Top[5]], Seen]
  : S extends `^${infer R}` | `$${infer R}` ? RxAtom<R, "no", true, Stack, Top, Seen | "anchor">
  : S extends `*${string}` | `+${string}` | `?${string}` ? RxFail<"there is nothing here to repeat">
  : S extends `${string}${infer R}` ? RxAtom<R, "no", false, Stack, Top, Seen>
  : RxFail<"a regular expression is written as a literal">;

// one atom read, then its repetition
type RxAtom<R extends string, D extends RxDigits, Empty extends boolean, Stack extends RxFrame[], Top extends RxFrame, Seen extends string> =
  RxQuant<R> extends [infer Z extends boolean, infer _M, infer Rest extends string, infer Lazy extends boolean]
    ? ["go", Rest, Stack,
        [Top[0], RxJoin<Top[1], Z extends true ? "no" : D>, Top[2], RxAnd<Top[3], RxOr<Empty, Z>>, Top[4], Top[5]],
        Seen | (Lazy extends true ? "lazy" : never)]
    : never;

// a `)`: the group's names, what its repetition does to them, and what it adds to the group around
type RxClose<R extends string, Stack extends RxFrame[], Top extends RxFrame, Seen extends string> =
  Stack extends [...infer Below extends RxFrame[], infer P extends RxFrame]
    ? RxQuant<R> extends [infer Z extends boolean, infer M extends boolean, infer Rest extends string, infer Lazy extends boolean]
      ? ((Top[2] extends true ? RxOptional<Top[5]> : Top[5])
          | (Top[0] extends "" ? never : `${Top[0]}:${Top[1] extends "none" ? "no" : Top[1] & ("yes" | "no" | "unsure")}:always`)
        ) extends infer All extends RxGroup
        ? [M, [All] extends [never] ? false : true] extends [true, true]
          ? RxFail<`the group \`${RxName<All>}\` is inside a repetition, which would keep only its last turn`>
          : [Extract<RxName<P[5]>, RxName<All>>] extends [never]
            ? ["go", Rest, Below,
                [P[0], RxJoin<P[1], Top[1] extends "no" ? "no" : "unsure">, P[2], RxAnd<P[3], RxOr<RxOr<Top[3], Top[4]>, Z>>, P[4],
                  P[5] | (Z extends true ? RxOptional<All> : All)],
                Seen | (Lazy extends true ? "lazy" : never)]
            : RxFail<`two groups are named \`${RxName<All>}\``>
        : never
      : never
    : RxFail<"unexpected )">;

// The loop, and nothing else: a tail call, which `tsc` follows about a thousand times.
type RxRun<State> =
  State extends ["go", infer S extends string, infer Stack extends RxFrame[], infer Top extends RxFrame, infer Seen extends string]
    ? RxRun<RxStep<S, Stack, Top, Seen>>
    : State;
type RxRead<S extends string> = RxRun<["go", S, [], RxTop, never]>;

// `tsc` follows the loop about a thousand times. A longer pattern is left to the compiler, rather
// than refused here: sixteen characters a step, sixty steps.
type RxLong<S extends string, Steps extends 0[] = []> =
  Steps["length"] extends 60 ? true
  : S extends `${infer _a}${infer _b}${infer _c}${infer _d}${infer _e}${infer _f}${infer _g}${infer _h}${infer _i}${infer _j}${infer _k}${infer _l}${infer _m}${infer _n}${infer _o}${infer _p}${infer R}`
    ? RxLong<R, [...Steps, 0]> : false;

// the fields a match has: a group of digits is an `Int`, one that may take no part an `Option`
type RxValue<D> = D extends "yes" ? Int : D extends "unsure" ? any : string;
type RxFields<G extends RxGroup> = {
  readonly [E in G as RxName<E>]: E extends `${string}:${infer K}:${infer When}`
    ? When extends "maybe" ? Option<RxValue<K>> : RxValue<K> : never;
};
// written out, so that hovering shows the fields and not how they were worked out
type RxShown<T> = { [K in keyof T]: T[K] } & {};
type RxMatch<P extends string> =
  string extends P ? any : RxLong<P> extends true ? any : RxRead<P> extends { groups: infer G extends RxGroup } ? RxShown<RxFields<G>> : any;
type RxChecked<P extends string> =
  string extends P ? CompileError<"a regular expression is written as a literal">
  : RxLong<P> extends true ? unknown : RxRead<P> extends RxFail<infer M> ? CompileError<M> : unknown;
// a lexer's rule: no anchors, nothing lazy, and it has to read something
type RxRule<P extends string, Name extends string> =
  string extends P ? CompileError<"a rule's pattern is a literal">
  : RxLong<P> extends true ? unknown : RxRead<P> extends infer Read
    ? Read extends RxFail<infer M> ? CompileError<M>
      : Read extends { empty: infer Empty; seen: infer Seen }
        ? "anchor" extends Seen ? CompileError<"anchors and word boundaries have no meaning where tokens follow one another">
          : "lazy" extends Seen ? CompileError<"a lexer takes the longest match, so a repetition cannot be lazy">
          : Empty extends true ? CompileError<`the rule \`${Name}\` can match nothing`> : unknown
        : unknown
    : unknown;

declare function regex<const P extends string>(pattern: P & RxChecked<P>): Regex<RxMatch<P>>;
declare function skip<const P extends string>(pattern: P & RxRule<P, "skip">): SkipRule;
declare function lexer<const R extends LexRules>(
  rules: R & { readonly [K in keyof R]: R[K] extends string ? RxRule<R[K], K & string> : unknown },
): Lexer<KindsOf<R>>;
