open$f,'<../../inputs/day1.txt';@n=<$f>;$s{$_}++foreach@n;@i=sort{$s{$b}<=>$s{$a}}keys%s;printf("%d\n%d\n",$i[0]*$i[1]*$i[2],$i[-1]*$i[-2]*$i[-3]);
