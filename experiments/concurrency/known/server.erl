%% server.go's program on BEAM: C sessions, R questions each, a CRC-32 of B bytes the work, 64 stores. A store's counts are in its process dictionary, the nearest BEAM has
%% to an array one process writes.
%% erlc server.erl && erl -noshell -s server main C R B
-module(server).
-export([main/1]).

-define(MASK, 16#FFFFFFFFFFFFFFFF).

store() ->
    receive
        {K, From} ->
            N = case get(K) of undefined -> 1; V -> V + 1 end,
            put(K, N), From ! N, store();
        stop -> ok
    end.

session(_, _, _, 0, Sum, Main) -> Main ! {done, Sum};
session(Stores, Req, At, Left, Sum, Main) ->
    H = erlang:crc32(Req),
    A = (At * 6364136223846793005 + 1442695040888963407 + H) band ?MASK,
    element((A bsr 40) rem 64 + 1, Stores) ! {(A bsr 20) rem 1024, self()},
    receive N -> session(Stores, Req, A, Left - 1, Sum + N, Main) end.

run(C, R, Req) ->
    Self = self(),
    L = [spawn(fun store/0) || _ <- lists:seq(1, 64)],
    Stores = list_to_tuple(L),
    T = erlang:monotonic_time(nanosecond),
    [spawn(fun() -> session(Stores, Req, (I * 16#9E3779B97F4A7C15) band ?MASK, R, 0, Self) end) || I <- lists:seq(0, C - 1)],
    Sum = lists:sum([receive {done, S} -> S end || _ <- lists:seq(1, C)]),
    El = erlang:monotonic_time(nanosecond) - T,
    [P ! stop || P <- L],
    {El / (C * R), Sum}.

main(As) ->
    [C, R, B] = [list_to_integer(atom_to_list(X)) || X <- As],
    Req = list_to_binary([(I * 7) band 255 || I <- lists:seq(0, B - 1)]),
    run(C, R div 10 + 1, Req),
    Rs = lists:sort([run(C, R, Req) || _ <- lists:seq(1, 5)]),
    {M, Sum} = lists:nth(3, Rs),
    {Lo, _} = hd(Rs), {Hi, _} = lists:last(Rs),
    io:format("erlang C=~p B=~p: ~.1f ns a question (min ~.1f max ~.1f), sum ~p~n", [C, B, M, Lo, Hi, Sum]),
    halt().
