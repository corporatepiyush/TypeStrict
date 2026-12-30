const L=4000000,c=new Uint8Array(L);c[0]=c[1]=1;for(let p=2;p*p<L;p++)if(!c[p])for(let q=p*p;q<L;q+=p)c[q]=1;let primes=0,both=0,either=0,only=0,ps=0;
for(let i=0;i<L;i++){if(!c[i])primes++;const s=i%7===0,t=i%3===0;if(s&&t)both++;if(s||t)either++;if(s&&!t)only++;if(s&&!c[i])ps++;}console.log(`${primes} ${both} ${either} ${only} ${ps}`);
