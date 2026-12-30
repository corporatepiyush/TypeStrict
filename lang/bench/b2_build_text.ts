const report = range(0, 20000).fold("", (acc, i) => acc + i.show() + ",");
export const main: Main = print(report.length().show());
