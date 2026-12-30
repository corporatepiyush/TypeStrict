const nx=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),mix=(h,v)=>(h*131+v)%1000000007;
const point=i=>{const a=nx(i*2+1),b=nx(nx(a));return{x:Math.floor(nx(a)/256)%100000,y:Math.floor(b/256)%100000,id:i};};
// every query answered by looking at every point
const report=(n)=>{const P=[];for(let i=0;i<n;i++)P.push(point(i));let h=0;for(let q=0;q<=300;q++){const c=point(q+1000000);let best=Infinity,count=0,sum=0;for(const p of P){const d=(p.x-c.x)**2+(p.y-c.y)**2;if(d<best)best=d;if(Math.abs(p.x-c.x)<=2000&&Math.abs(p.y-c.y)<=2000){count++;sum+=p.id;}}if(q<300)h=mix(mix(mix(h,best%1000000007),count),sum%1000000007);}return `${n} ${h}`;};
console.log(report(10000));
