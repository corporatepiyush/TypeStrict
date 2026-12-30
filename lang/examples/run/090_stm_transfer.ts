type Bank = { from: Ref<Int>; to: Ref<Int> };
const transfer = (bank: Bank, amount: Int): STM<boolean> => bank.from.read().andThen((balance) =>
  balance < amount ? done(false) : bank.from.write(balance - amount).andThen(() => bank.to.update((v) => v + amount)).map(() => true));
const open_: STM<Bank> = ref(100).andThen((from) => ref(0).map((to) => ({ from: from, to: to })));
export const main: Main = atomically(open_).andThen((bank) =>
    parallel(range(0, 30), () => atomically(transfer(bank, 7)))
      .andThen((oks) => atomically(bank.from.read().andThen((a) => bank.to.read().map((b) => text(oks.filter((x) => x).len() === 14) + " " + a.show() + " " + b.show())))))
  .andThen((report) => print(report));
