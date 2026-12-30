export const lie = (n) => n; // returns a number although the type says String
export const log = (s) => () => console.log(typeof s, "came back where a String was declared");
