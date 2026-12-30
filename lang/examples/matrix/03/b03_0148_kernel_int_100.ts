export const main: Main = Do(function* () {
const xs = list<Int>(-421, 478, 877, -717, 900, 945, -393, 81, 882, 494, -201, -678, -72, -69, 154, 526, 424, -768, 239, 834, 973, 433, -364, -233, 756, -650, -804, 74, -47, 489, -786, -817, -620, 899, 922, 642, -587, -35, 835, -877, 366, -999, -134, 475, 40, -335, 121, -147, -377, 966, -281, 575, 412, 243, 328, 603, -717, -453, -314, -832, 75, -387, 745, -74, -776, 676, 484, 487, 702, 129, 914, -823, -978, -494, -511, 593, -488, 307, 802, -683, 928, 176, 394, -266, -46, 617, 712, -849, 262, -408, 918, -623, -497, 397, 435, 688, 829, 974, -643, -96);
  yield* print(xs.sum());
  yield* print(show(xs.minimum()));
  yield* print(show(xs.maximum()));
  yield* print(show(xs.sorted()));
  yield* print(show(xs.sorted().reverse()));
  yield* print(show(xs.runningSum()));
  yield* print(show(xs.unique()));
  return yield* print(show(xs));
});
