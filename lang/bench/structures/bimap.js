const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r,mix=(h,v)=>(h*131+v)%1000000007;
const f=new Map(),b=new Map();const un=k=>{if(f.has(k)){b.delete(f.get(k));f.delete(k);}};let seed=71;
for(let i=0;i<50000;i++){const a=next(seed),c=next(a),k=pick(a,4000),v=pick(c,4000);if(Math.floor(c/8)%5===0)un(k);else{un(k);if(b.has(v))un(b.get(v));f.set(k,v);b.set(v,k);}seed=c;}
const h=m=>[...m.keys()].sort((x,y)=>x-y).reduce((t,k)=>mix(mix(t,k),m.get(k)),0);console.log(`${f.size} ${b.size} ${h(f)} ${h(b)}`);
