const classify = (n: Int): string => n < 0 ? "negative" : n === 0 ? "zero" : "positive";
export const main: Main = print(classify(-5), classify(0), classify(9));
