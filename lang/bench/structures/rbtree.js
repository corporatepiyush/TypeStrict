// The naive model the ordered sets are checked against: a sorted array.
const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r,mix=(h,v)=>(h*131+v)%1000000007;
let keys=[],seed=1;const at=k=>{let lo=0,hi=keys.length;while(lo<hi){const m=(lo+hi)>>1;keys[m]<k?lo=m+1:hi=m;}return lo;};
const step=n=>{for(let i=0;i<=n;i++){const s=next(seed),k=pick(s,5003),rm=Math.floor(s/8)%3===0;if(i<n){const p=at(k);if(rm){if(keys[p]===k)keys.splice(p,1);}else if(keys[p]!==k)keys.splice(p,0,k);seed=s;}}};
const summary=()=>{let hits=0;for(let k=0;k<5003;k+=7)if(keys[at(k)]===k)hits++;return `size=${keys.length} hash=${keys.reduce(mix,0)} min=${keys.length?keys[0]:-1} max=${keys.length?keys[keys.length-1]:-1} hits=${hits} sound=true`;};
step(30000);const a=summary();step(30000);console.log(a+"\n"+summary());
