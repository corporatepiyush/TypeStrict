const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r;
const make=(seed,stride)=>{const s=new Set();for(let i=0;i<40000;i++){seed=next(seed);s.add(Math.floor(seed/16)%4<3?(pick(seed,190000)*stride)%196608:pick(seed,4000000));}return s;};
const a=make(33,1),b=make(35,3);let n=0;for(const x of a)if(b.has(x))n++;console.log(`${a.size} ${b.size} ${n} ${a.size+b.size-n}`);
