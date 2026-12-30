const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r,mix=(h,v)=>(h*131+v)%1000000007;
const m=new Map();let seed=3,total=0;for(let i=0;i<100000;i++){seed=next(seed);const k=pick(seed,2000),w=Math.floor(seed/8)%3;if(w===0){const n=m.get(k);if(n!==undefined){n<=1?m.delete(k):m.set(k,n-1);total--;}}else{m.set(k,(m.get(k)||0)+w);total+=w;}}
let h=0,top=0;for(const k of [...m.keys()].sort((a,b)=>a-b)){h=mix(mix(h,k),m.get(k));top=Math.max(top,m.get(k));}console.log(`${total} ${m.size} ${top} ${h}`);
