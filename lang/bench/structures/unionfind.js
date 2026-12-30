const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r;const E=[];let seed=29;
for(let i=0;i<150000;i++){const a=next(seed),b=next(a),c=next(b);E.push([pick(a,10000),pick(b,100000),pick(c,100000)]);seed=c;}
E.sort((x,y)=>x[0]-y[0]||x[1]-y[1]||x[2]-y[2]);const p=[...Array(100000).keys()];const find=x=>{while(p[x]!==x){p[x]=p[p[x]];x=p[x];}return x;};
let w=0,u=0;for(const[wt,a,b]of E){const x=find(a),y=find(b);if(x!==y){p[x]=y;w+=wt;u++;}}console.log(`${w} ${u} ${100000-u}`);
