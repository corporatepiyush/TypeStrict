const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r,mix=(h,v)=>(h*131+v)%1000000007;
const v=new Float64Array(65536);let seed=39,seen=0;for(let i=0;i<20000;i++){const a=next(seed),b=next(a),x=pick(a,65536),y=pick(b,65536),f=Math.min(x,y),t=Math.max(x,y)+1;
if(Math.floor(a/8)%2===0){const d=pick(a,100);for(let j=f;j<t;j++)v[j]+=d;}else{let s=0,m=0;for(let j=f;j<t;j++){s+=v[j];if(v[j]>m)m=v[j];}seen=mix(mix(seen,s%1000000007),m);}seed=b;}console.log(String(seen));
