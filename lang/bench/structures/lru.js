const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r,mix=(h,v)=>(h*131+v)%1000000007;
const m=new Map();let seed=91,hits=0,misses=0;for(let i=0;i<200000;i++){seed=next(seed);const k=Math.floor(seed/16)%10<8?pick(seed,900):pick(seed,20000);if(m.has(k)){const v=m.get(k);m.delete(k);m.set(k,v);hits++;}else{if(m.size>=1000)m.delete(m.keys().next().value);m.set(k,k*k);misses++;}}
let h=0;for(const k of m.keys())h=mix(h,k);console.log(`${hits} ${misses} ${m.size} ${h}`);
