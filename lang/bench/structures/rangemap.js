const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r,mix=(h,v)=>(h*131+v)%1000000007;
const a=new Int32Array(1001000).fill(-1);let seed=21;for(let i=0;i<20000;i++){const x=next(seed),y=next(x);const f=pick(x,999000),l=pick(y,997)+1;a.fill(i,f,f+l);seed=y;}
let covered=0;for(let i=0;i<a.length;i++)if(a[i]>=0)covered++;let h=0;for(let i=0;i<50000;i++)h=mix(h,a[(i*7919)%1000000]+1);console.log(`${covered} ${h}`);
