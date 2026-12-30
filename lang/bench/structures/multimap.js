const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r,mix=(h,v)=>(h*131+v)%1000000007;
const m=new Map();let seed=5;for(let i=0;i<60000;i++){seed=next(seed);const k=pick(seed,3000),v=Math.floor(seed/32)%17;if(Math.floor(seed/8)%5===0){const a=m.get(k);if(a){const l=a.filter(x=>x!==v);l.length?m.set(k,l):m.delete(k);}}else{m.has(k)?m.get(k).push(v):m.set(k,[v]);}}
let h=0,c=0;for(const k of [...m.keys()].sort((a,b)=>a-b)){c+=m.get(k).length;h=m.get(k).reduce(mix,mix(h,k));}console.log(`${m.size} ${c} ${h}`);
