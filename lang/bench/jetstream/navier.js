const n=128,row=n+2,size=row*row,IT=20;const ix=(i,j)=>i+row*j;
function boundary(x,b){const fx=b===1?-1:1,fy=b===2?-1:1;for(let i=1;i<=n;i++){x[ix(0,i)]=fx*x[ix(1,i)];x[ix(n+1,i)]=fx*x[ix(n,i)];x[ix(i,0)]=fy*x[ix(i,1)];x[ix(i,n+1)]=fy*x[ix(i,n)];}
const m=n+1;x[ix(0,0)]=0.5*(x[ix(1,0)]+x[ix(0,1)]);x[ix(0,m)]=0.5*(x[ix(1,m)]+x[ix(0,n)]);x[ix(m,0)]=0.5*(x[ix(n,0)]+x[ix(m,1)]);x[ix(m,m)]=0.5*(x[ix(n,m)]+x[ix(m,n)]);return x;}
function solve(x,x0,a,c,b){const inv=1/c;for(let k=0;k<IT;k++){for(let j=1;j<=n;j++){let last=x[ix(0,j)];for(let i=1;i<=n;i++){const at=ix(i,j);last=x[at]=(x0[at]+a*(last+x[at+1]+x[at-row]+x[at+row]))*inv;}}boundary(x,b);}return x;}
const diffuse=(x,x0,b)=>solve(x,x0,0,1,b);
function project(u,v,p,div){const h=-0.5/128;for(let j=1;j<=n;j++)for(let i=1;i<=n;i++){const at=ix(i,j);p[at]=0;div[at]=h*(u[at+1]-u[at-1]+v[at+row]-v[at-row]);}
boundary(div,0);boundary(p,0);solve(p,div,1,4,0);const s=0.5*128;for(let j=1;j<=n;j++)for(let i=1;i<=n;i++){const at=ix(i,j);u[at]-=s*(p[at+1]-p[at-1]);v[at]-=s*(p[at+row]-p[at-row]);}boundary(u,1);boundary(v,2);}
function advect(d,d0,u,v,b,dt){for(let j=1;j<=n;j++)for(let i=1;i<=n;i++){const at=ix(i,j);let x=Math.min(Math.max(i-dt*128*u[at],0.5),128.5),y=Math.min(Math.max(j-dt*128*v[at],0.5),128.5);const i0=Math.trunc(x),j0=Math.trunc(y),s1=x-i0,t1=y-j0;
d[at]=(1-s1)*((1-t1)*d0[ix(i0,j0)]+t1*d0[ix(i0,j0+1)])+s1*((1-t1)*d0[ix(i0+1,j0)]+t1*d0[ix(i0+1,j0+1)]);}boundary(d,b);return d;}
const blank=()=>new Array(size).fill(0.0);
let dens=blank(),dens0=blank(),u=blank(),u0=blank(),v=blank(),v0=blank();
for(let f=0;f<15;f++){for(let k=20;k>0;k--){const i=(k*17)%127+1,j=(k*31)%127+1;dens[ix(i,j)]+=5;u[ix(i,j)]+=0.3;v[ix(j,i)]+=0.2;}
const dt=0.1;const u1=diffuse(u0,u,1),v1=diffuse(v0,v,2);project(u1,v1,u,v);
const au=u1,av=v1,ap=u,adiv=v;const u2=advect(ap,au,au,av,1,dt),v2=advect(adiv,av,au,av,2,dt);project(u2,v2,au,av);
const d1=diffuse(dens0,dens,0),d2=advect(dens,d1,u2,v2,0,dt);dens=d2;dens0=d1;u=u2;u0=au;v=v2;v0=av;}
console.log(dens.reduce((t,x)=>t+x,0).toFixed(6),u.reduce((t,x)=>t+Math.abs(x),0).toFixed(6));
