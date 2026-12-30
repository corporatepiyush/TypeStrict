// expect: `Untrusted` cannot be printed
export const main: Main = print(untrustedOf(noBytes));
