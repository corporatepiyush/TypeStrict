const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r,mix=(h,v)=>(h*131+v)%1000000007;
const m=new Map();let seed=11;for(let i=0;i<60000;i++){seed=next(seed);const k=pick(seed,5000),sc=Math.floor(seed/16)%100000;if(Math.floor(seed/8)%6===0)m.delete(k);else m.set(k,sc);}
const o=[...m].map(([k,s])=>[s,k]).sort((a,b)=>a[0]-b[0]||a[1]-b[1]);const lower=s=>{let lo=0,hi=o.length;while(lo<hi){const x=(lo+hi)>>1;o[x][0]<s?lo=x+1:hi=x;}return lo;};
let all=0;for(const[,k]of o)all=mix(all,k);let h=0;for(let i=0;i<2000;i++){const low=(i*997)%100000;for(let j=lower(low);j<o.length&&o[j][0]<=low+200;j++)h=mix(h,o[j][1]);}
console.log(`${m.size} ${o.length} ${all} ${h}`);
