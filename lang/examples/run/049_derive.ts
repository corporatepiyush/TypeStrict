type Card = { rank: Int; suit: string };
const order = derive<Card>();
const cards = list<Card>({ rank: 12, suit: "hearts" }, { rank: 2, suit: "spades" }, { rank: 12, suit: "clubs" });
export const main: Main = print(join(cards.sortBy(order).map((c) => c.rank.show() + " " + c.suit), ", "));
