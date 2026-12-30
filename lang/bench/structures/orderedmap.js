const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r,mix=(h,v)=>(h*131+v)%1000000007;
const m=new Map();let seed=81;for(let i=0;i<80000;i++){seed=next(seed);const k=pick(seed,3000);if(Math.floor(seed/8)%4===0)m.delete(k);else m.set(k,i);}
let h=0;for(const[k,v]of m)h=mix(mix(h,k),v);console.log(`${m.size} ${h}`);
