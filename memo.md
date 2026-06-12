
graphics.DistanceTraveled 走破距離
static.TrackSplineLength コース長。現状これでコースを識別するしかない。

スタンバイ前とゴールが確定するとPhisicsがPackerId以外がゼロになる。
3D座標はgraphicsにプレイヤーのみあった。
スプリットタイム、ゴールタイムなどがわからないっぽい？

graphicsは描画ごとに更新（FPSに準拠）、
physicsは1KHzで更新
staticはセッション開始時と終了時のみ（終了時はゼロクリア）
