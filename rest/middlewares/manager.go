package middleware;
import ("net/http");

type middleware func(http.Handler) http.Handler;


func Use(route http.Handler,m ... middleware)http.Handler{
next :=route;
for _,mid:=range m{
next=mid(next);
}
return next
}

func With(next http.Handler,m ... middleware)http.Handler{
for _,mid:=range m{
next=mid(next);
}
return next;
}