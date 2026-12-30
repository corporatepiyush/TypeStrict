// expect: zero is not allowed here
export const main: Main = print(pbkdf2Sha256(noBytes, noBytes, 0).length());
