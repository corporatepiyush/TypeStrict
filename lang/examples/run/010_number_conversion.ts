const parsed = (s: string): string => match(s.parseInt(), { some: (v) => "int " + v.value.show(), none: () => match(s.parseFloat(), { some: (f) => "float " + text(f.value), none: () => "not a number" }) });
export const main: Main = print(parsed("42"), parsed("2.5"), parsed("abc"), finite(1 / 0).map((f) => "finite").orElse("infinite"));
