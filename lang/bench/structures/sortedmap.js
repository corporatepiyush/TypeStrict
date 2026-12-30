const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r,mix=(h,v)=>((h*131+v)%1000000007+1000000007*0)%1000000007;
const m=new Map();let seed=9;for(let i=0;i<60000;i++){seed=next(seed);const k=pick(seed,100003);if(Math.floor(seed/8)%4===0)m.delete(k);else m.set(k,(m.get(k)||0)+1);}
const keys=[...m.keys()].sort((a,b)=>a-b);const lower=k=>{let lo=0,hi=keys.length;while(lo<hi){const x=(lo+hi)>>1;keys[x]<k?lo=x+1:hi=x;}return lo;};
const rem=(a,b)=>a%b;let h=0;for(let i=0;i<3000;i++){const at=(i*37)%100103;let j=lower(at);const ceil=j<keys.length?keys[j]:-1;const floor=keys[j]===at?at:(j>0?keys[j-1]:-1);let inside=0;for(;j<keys.length&&keys[j]<=at+50;j++)inside+=m.get(keys[j]);h=rem(rem(rem(h*131+floor,1000000007)*131+ceil,1000000007)*131+inside,1000000007);}
let t=0;for(const k of keys)t=(t*131+k+m.get(k))%1000000007;console.log(`${keys.length} ${keys[0]} ${keys[keys.length-1]} ${t} ${h}`);
