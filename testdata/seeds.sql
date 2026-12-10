-- ============================================================================
-- 1. USERS (18件)
-- password: <username>password
-- ============================================================================
INSERT INTO users (id, username, avatar_data, email, password_hash) VALUES
    -- 既存ユーザー
    ('01ARZ3NDEKTSV4RRFFQ69G5FB5', 'mii',    'https://api.dicebear.com/9.x/notionists/svg?seed=mii&backgroundColor=e8efe6',    'mii@example.test',    '$2a$10$iRwAgDkPJKW0L4UUrXkEPOQDMnjz1j6md7UtnUDbf7Dbft.7K2EqO'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB6', 'haru',   'https://api.dicebear.com/9.x/notionists/svg?seed=haru&backgroundColor=f3e8e2',   'haru@example.test',   '$2a$10$ZdVOF6bO/d50m6r9nYdX4e5.5xF9.J1ELLxoCBvn2fDRSyb9h66Ie'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB7', 'ao',     'https://api.dicebear.com/9.x/notionists/svg?seed=ao&backgroundColor=e4edf0',     'ao@example.test',     '$2a$10$0y6Y7nhoq1lTEdgOMAoASuYvQ.XIFMoBj.9jqYHWFCKEC1ksO/iOK'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB8', 'yuki',   'https://api.dicebear.com/9.x/notionists/svg?seed=yuki&backgroundColor=f2efe4',   'yuki@example.test',   '$2a$10$a0.lAtqBE3MQb25yoRHZhOLDwRrEKRKqPVm6oxewdhn1hctxowdZ6'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB9', 'nana',   'https://api.dicebear.com/9.x/notionists/svg?seed=nana&backgroundColor=efe6ee',   'nana@example.test',   '$2a$10$TIgC5Al8vj0wZD9UMolpMebY50MB8nKIE3Ry.VMkBOhBiwIaGGRo6'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FBA', 'kei',    'https://api.dicebear.com/9.x/notionists/svg?seed=kei&backgroundColor=e8efe6',    'kei@example.test',    '$2a$10$KPM6Gto1yVbhCYudFJOhF.G8CFIdx9Cvx13horM26fwxnDPsJ5R0O'),
    -- 追加ユーザー
    ('01ARZ3NDEKTSV4RRFFQ69G5FC0', 'ren',    'https://api.dicebear.com/9.x/notionists/svg?seed=ren&backgroundColor=e4edf0',    'ren@example.test',    '$2a$10$9AimnVQnmJDBcvITwSLqF.chXaHOC00H.wx0bQypIVOPa7M0/Z7PO'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC1', 'hana',   'https://api.dicebear.com/9.x/notionists/svg?seed=hana&backgroundColor=f3e8e2',   'hana@example.test',   '$2a$10$.s6ELys8ZHJy3tHtU.DMUO0epijiViCywG3afKpWScgScmzu0uRKa'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC2', 'sora',   'https://api.dicebear.com/9.x/notionists/svg?seed=sora&backgroundColor=e4edf0',   'sora@example.test',   '$2a$10$DHeodU24A90B6Nf1matdc.MqpFhLyfnPuqp7XunbXU0bY47Std0q6'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC3', 'riku',   'https://api.dicebear.com/9.x/notionists/svg?seed=riku&backgroundColor=f2efe4',   'riku@example.test',   '$2a$10$FQvTfdVkL61DAxZGoRlDK.LR5kybeOpnkmz4r2b.BiJ8JFdca69W2'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC4', 'yua',    'https://api.dicebear.com/9.x/notionists/svg?seed=yua&backgroundColor=efe6ee',    'yua@example.test',    '$2a$10$LZN.kiBCmrDr78Hqn1TMyu50/JSLEM9zyyHQZrEVM66SBTkaMVq8y'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC5', 'kaito',  'https://api.dicebear.com/9.x/notionists/svg?seed=kaito&backgroundColor=e8efe6',  'kaito@example.test',  '$2a$10$ba/6MyXeLoRE7/TXZ8Y76.76HwgCRNXjS0RieF0U882phUdmTQZvq'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC6', 'mio',    'https://api.dicebear.com/9.x/notionists/svg?seed=mio&backgroundColor=f3e8e2',    'mio@example.test',    '$2a$10$WurYxnfqDn2ET9leEe5fIefFE89LzylGuK6w5EnGnGyr1UXu.Zm0i'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC7', 'taku',   'https://api.dicebear.com/9.x/notionists/svg?seed=taku&backgroundColor=e4edf0',   'taku@example.test',   '$2a$10$v8b/HroxzgtBtwrNI1mix.hhWUh/eX.1HCJmcSmvo1iEoH28.pSGe'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC8', 'rin',    'https://api.dicebear.com/9.x/notionists/svg?seed=rin&backgroundColor=efe6ee',    'rin@example.test',    '$2a$10$v1C0IcXbytOHWZn5gRoVBO1Y3MittMc6TnkneWniOI1r8gLPp5b/C'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC9', 'daiki',  'https://api.dicebear.com/9.x/notionists/svg?seed=daiki&backgroundColor=f2efe4',  'daiki@example.test',  '$2a$10$8zQfiVU3LujBa7ghgF9INuuzqamxvo/eJcSPkr3fi.sDO3iIy.uK.'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FCA', 'sakura', 'https://api.dicebear.com/9.x/notionists/svg?seed=sakura&backgroundColor=f3e8e2', 'sakura@example.test', '$2a$10$aKoQE39ujQpKRMS.HL7Gq.v91jy/uAF4catQALbRXyBVgh1fYMLdS'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FCB', 'sho',    'https://api.dicebear.com/9.x/notionists/svg?seed=sho&backgroundColor=e8efe6',    'sho@example.test',    '$2a$10$wm.6vbb6J/hdN.0V8vyKvue5CRXf2CU4fNKP6S1sn9TTlSso5nlA6')
ON DUPLICATE KEY UPDATE id = id;

-- ============================================================================
-- 2. PRODUCTS (150件: 既存30件 + 追加120件)
-- ============================================================================
INSERT INTO items
    (id, seller_id, title, price, details, category, subcategory, quality, sold_status)
VALUES
    -- サブカテゴリを定義したためさらに追加
    -- 既存アイテム (30件: カテゴリ名統一・サブカテゴリ付与)
    ('01ARZ3NDEKTSV4RRFFQ69G5FBB', '01ARZ3NDEKTSV4RRFFQ69G5FB5', 'レザーショルダーバッグ', 4800, 'やわらかな本革のショルダーバッグ。使用感少なめです。', 'ファッション', '靴・バッグ', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FBC', '01ARZ3NDEKTSV4RRFFQ69G5FB6', 'フィルムカメラ OLYMPUS', 7600, '動作確認済み。レトロな写真が撮れます。', '家電・スマホ・カメラ', 'カメラ', 'やや傷や汚れあり', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FBD', '01ARZ3NDEKTSV4RRFFQ69G5FB7', 'ハンドメイド フラワーベース', 2200, '一点ものの小さな花瓶。デスクにもぴったり。', 'インテリア・日用品', '雑貨・小物', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FBE', '01ARZ3NDEKTSV4RRFFQ69G5FB8', '北欧デザインの腕時計', 5900, 'シンプルで合わせやすいデザインです。電池交換済み。', 'ファッション', 'アクセサリー・小物', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FBF', '01ARZ3NDEKTSV4RRFFQ69G5FB9', '暮らしのうつわ 2枚セット', 3400, '作家さんの器です。食卓が明るくなります。', 'インテリア・日用品', 'キッチン・食器', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FBG', '01ARZ3NDEKTSV4RRFFQ69G5FBA', 'キャンバススニーカー', 2800, '春色のスニーカー。数回着用しました。', 'ファッション', '靴・バッグ', 'やや傷や汚れあり', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FD0', '01ARZ3NDEKTSV4RRFFQ69G5FC0', 'ヴィンテージ デニムジャケット Mサイズ', 6500, '程よい色落ちが魅力のデニムジャケット。春・秋に活躍します。', 'ファッション', 'アウター', 'やや傷や汚れあり', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FD1', '01ARZ3NDEKTSV4RRFFQ69G5FC1', 'カシミヤ100% ストール ベージュ', 8900, '肌触りの良いカシミヤストールです。クリーニング済み。', 'ファッション', 'アクセサリー・小物', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FD2', '01ARZ3NDEKTSV4RRFFQ69G5FC4', 'ミニマル レザー財布 二つ折り', 4200, 'コンパクトでポケットに収まりやすい本革財布です。', 'ファッション', 'アクセサリー・小物', '目立った傷や汚れなし', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FD3', '01ARZ3NDEKTSV4RRFFQ69G5FC6', 'UVカット サングラス べっ甲柄', 1980, '試着のみの美品です。専用ケースをお付けします。', 'ファッション', 'アクセサリー・小物', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FD4', '01ARZ3NDEKTSV4RRFFQ69G5FC2', 'ノイズキャンセリング ワイヤレスヘッドホン', 14800, '音質良好、バッテリー持ちも問題ありません。充電ケーブル付属。', '家電・スマホ・カメラ', 'オーディオ・イヤホン', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FD5', '01ARZ3NDEKTSV4RRFFQ69G5FC3', 'メカニカルキーボード 茶軸 テンキーレス', 9200, '打鍵感が心地よい茶軸モデル。キーキャップ洗浄済みです。', '家電・スマホ・カメラ', 'PC・周辺機器', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FD6', '01ARZ3NDEKTSV4RRFFQ69G5FC5', 'Bluetooth ポータブルスピーカー 防水', 3600, 'アウトドアやお風呂でも使える防水スピーカーです。', '家電・スマホ・カメラ', 'オーディオ・イヤホン', 'やや傷や汚れあり', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FD7', '01ARZ3NDEKTSV4RRFFQ69G5FC7', 'ミラーレス一眼用 単焦点レンズ 35mm', 21500, '明るいボケ感が楽しめます。レンズフード・キャップ付き。', '家電・スマホ・カメラ', 'カメラ', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FD8', '01ARZ3NDEKTSV4RRFFQ69G5FC8', '真鍮のデスクランプ LED電球付き', 7400, '温かみのある光で読書灯に最適です。高さ調整可能。', 'インテリア・日用品', '家具・照明', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FD9', '01ARZ3NDEKTSV4RRFFQ69G5FCA', 'コーヒードリッパー＆サーバーセット', 3100, '耐熱ガラス製。ハンドドリップを始めたい方におすすめです。', 'インテリア・日用品', 'キッチン・食器', '未使用に近い', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDA', '01ARZ3NDEKTSV4RRFFQ69G5FB7', 'リネン クッションカバー 2枚組', 2400, 'ナチュラルな風合いの生成りリネン。45×45cm対応。', 'インテリア・日用品', '寝具・ファブリック', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDB', '01ARZ3NDEKTSV4RRFFQ69G5FB9', 'アロマディフューザー 超音波式', 2900, '間接照明としても使える木目調デザイン。動作確認済み。', 'インテリア・日用品', '雑貨・小物', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDC', '01ARZ3NDEKTSV4RRFFQ69G5FC9', 'Webデザイン基礎教本 改訂版', 1500, '書き込みなし。カバーにわずかなスレがあります。', '本・音楽・ゲーム', '本・参考書', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDD', '01ARZ3NDEKTSV4RRFFQ69G5FCB', 'アナログレコード ジャズ名盤 LP', 3800, '盤面良好、音飛びなし。ジャケットも綺麗な状態です。', '本・音楽・ゲーム', 'CD・DVD・Blu-ray', '目立った傷や汚れなし', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDE', '01ARZ3NDEKTSV4RRFFQ69G5FC0', 'ボードゲーム カタン スタンダード版', 2700, 'パーツ欠品なし。友人との集まりで数回遊びました。', '本・音楽・ゲーム', 'ボードゲーム', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDF', '01ARZ3NDEKTSV4RRFFQ69G5FC3', 'アルゴリズム図鑑＆設計入門 2冊セット', 2600, 'エンジニア初学者におすすめの2冊セットです。', '本・音楽・ゲーム', '本・参考書', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDG', '01ARZ3NDEKTSV4RRFFQ69G5FC5', 'ソロキャンプ用 アルミクッカーセット', 3300, '軽量でスタッキング可能。収納メッシュ袋付きです。', 'スポーツ・アウトドア', 'キャンプ・登山', 'やや傷や汚れあり', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDH', '01ARZ3NDEKTSV4RRFFQ69G5FC7', 'ヨガマット 6mm ストラップ付き', 1800, '滑りにくいTPE素材。アルコール消毒済みです。', 'スポーツ・アウトドア', 'フィットネス・トレーニング', '目立った傷や汚れなし', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDJ', '01ARZ3NDEKTSV4RRFFQ69G5FC9', '折りたたみ アウトドアチェア 軽量', 4500, '耐荷重120kg。キャンプやフェスに便利です。', 'スポーツ・アウトドア', 'キャンプ・登山', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDK', '01ARZ3NDEKTSV4RRFFQ69G5FCB', 'ステンレス 真空断熱ボトル 500ml', 2100, '保温・保冷力抜群。未使用品ですが箱はありません。', 'スポーツ・アウトドア', 'キャンプ・登山', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDM', '01ARZ3NDEKTSV4RRFFQ69G5FC1', 'オーガニック ハンドクリーム 3本セット', 2500, 'ラベンダー・シトラス・ローズの香り。ギフトにも。', 'コスメ・美容', 'スキンケア', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDN', '01ARZ3NDEKTSV4RRFFQ69G5FC4', 'ボタニカル ヘアオイル 100ml', 1900, '残量9割以上。香りが合わなかったため出品します。', 'コスメ・美容', 'ヘアケア', '未使用に近い', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDP', '01ARZ3NDEKTSV4RRFFQ69G5FC6', '水彩絵の具 24色セット 筆付き', 2300, '数色のみ試し塗りしました。ほぼ新品状態です。', 'おもちゃ・ホビー', 'プラモデル・模型', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDQ', '01ARZ3NDEKTSV4RRFFQ69G5FCA', '観葉植物 モンステラ 陶器鉢付き', 4100, '元気に育っています。丁寧に梱包して発送します。', 'インテリア・日用品', '雑貨・小物', '目立った傷や汚れなし', 'sold'),

    -- 追加: ファッション (+13件 / 計20件)
    ('01ARZ3NDEKTSV4RRFFQ69G6001', '01ARZ3NDEKTSV4RRFFQ69G5FB5', 'オックスフォード ボタンダウンシャツ 白 L', 2100, 'ハリのある綿100%素材。オンオフ問わず着回せます。', 'ファッション', 'トップス', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6002', '01ARZ3NDEKTSV4RRFFQ69G5FB6', 'オーバーサイズ スウェット パーカー グレー', 3200, '裏起毛で暖かいヘビーウェイトパーカーです。', 'ファッション', 'トップス', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6003', '01ARZ3NDEKTSV4RRFFQ69G5FB7', 'メリノウール クルーネックニット ネイビー', 4500, 'チクチクしにくい上質なウールニット。毛玉少なめ。', 'ファッション', 'トップス', '未使用に近い', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6004', '01ARZ3NDEKTSV4RRFFQ69G5FB8', 'リネン混 バンドカラーシャツ ベージュ M', 1800, '涼しげな素材感で春夏にぴったりです。', 'ファッション', 'トップス', 'やや傷や汚れあり', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6005', '01ARZ3NDEKTSV4RRFFQ69G5FB9', '撥水 マウンテンパーカー カーキ M', 7800, '急な雨にも対応できる軽量シェルジャケット。', 'ファッション', 'アウター', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6006', '01ARZ3NDEKTSV4RRFFQ69G5FBA', 'ウール チェスターコート チャコール L', 12500, 'シルエットが綺麗な定番コート。ワンシーズン着用。', 'ファッション', 'アウター', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6007', '01ARZ3NDEKTSV4RRFFQ69G5FC0', '軽量 インナーダウンジャケット ブラック', 5400, 'コンパクトに収納できるポケッタブル仕様です。', 'ファッション', 'アウター', '未使用に近い', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6008', '01ARZ3NDEKTSV4RRFFQ69G5FC1', 'ワイド テーパード チノパンツ ベージュ', 2900, 'ゆとりのある腰回りで履き心地抜群です。', 'ファッション', 'ボトムス', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6009', '01ARZ3NDEKTSV4RRFFQ69G5FC2', 'ストレート セルビッジデニム 30インチ', 6200, 'これから色落ちを楽しめる濃紺デニムです。', 'ファッション', 'ボトムス', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6010', '01ARZ3NDEKTSV4RRFFQ69G5FC3', 'プリーツ ロングスカート くすみグリーン', 2600, 'ウエストゴムで楽に着られます。裏地付き。', 'ファッション', 'ボトムス', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6011', '01ARZ3NDEKTSV4RRFFQ69G5FC4', '本革 コインローファー ブラック 26.5cm', 9500, 'ソールの減りも少なく美品です。シューツリーは付属しません。', 'ファッション', '靴・バッグ', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6012', '01ARZ3NDEKTSV4RRFFQ69G5FC5', '帆布 トートバッグ A4対応 生成り', 1600, '通学・通勤に便利なマチ広トートです。', 'ファッション', '靴・バッグ', 'やや傷や汚れあり', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6013', '01ARZ3NDEKTSV4RRFFQ69G5FC6', 'シルバー925 チェーンネックレス 50cm', 3800, 'シンプルな喜平チェーン。クロスで磨き済みです。', 'ファッション', 'アクセサリー・小物', '目立った傷や汚れなし', 'available'),

    -- 追加: 本・音楽・ゲーム (+14件 / 計18件)
    ('01ARZ3NDEKTSV4RRFFQ69G6014', '01ARZ3NDEKTSV4RRFFQ69G5FC7', '統計学入門 基礎統計学Ⅰ 定番教科書', 1200, '大学の講義で使用しました。マーカー線少しあり。', '本・音楽・ゲーム', '本・参考書', 'やや傷や汚れあり', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6015', '01ARZ3NDEKTSV4RRFFQ69G5FC8', 'TOEIC L&R 公式問題集 音声DL付', 1900, '解答用紙は未使用です。書き込みありません。', '本・音楽・ゲーム', '本・参考書', '未使用に近い', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6016', '01ARZ3NDEKTSV4RRFFQ69G5FC9', '人気SF冒険漫画 1〜10巻セット', 3500, '新品購入後、一読して本棚で保管していました。', '本・音楽・ゲーム', '漫画', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6017', '01ARZ3NDEKTSV4RRFFQ69G5FCA', '日常系グルメ漫画 全6巻 完結セット', 2200, '日焼けも少なく綺麗な状態です。バラ売り不可。', '本・音楽・ゲーム', '漫画', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6018', '01ARZ3NDEKTSV4RRFFQ69G5FCB', '名作スポーツ漫画 文庫版 1〜12巻', 4200, '全巻カバー付き。週末の一気読みにどうぞ。', '本・音楽・ゲーム', '漫画', 'やや傷や汚れあり', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6019', '01ARZ3NDEKTSV4RRFFQ69G5FB5', 'シティポップ ベストアルバム CD 2枚組', 1650, '帯付き。PC取り込みのみのため盤面綺麗です。', '本・音楽・ゲーム', 'CD・DVD・Blu-ray', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6020', '01ARZ3NDEKTSV4RRFFQ69G5FB6', '名作アニメーション映画 Blu-ray 初回限定版', 4800, '特典ブックレット完備。ケースも美品です。', '本・音楽・ゲーム', 'CD・DVD・Blu-ray', '未使用に近い', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6021', '01ARZ3NDEKTSV4RRFFQ69G5FB7', 'クラシック ピアノ協奏曲集 CD 5枚BOX', 2400, '作業用BGMに最適な名演集です。', '本・音楽・ゲーム', 'CD・DVD・Blu-ray', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6022', '01ARZ3NDEKTSV4RRFFQ69G5FB8', 'オープンワールドRPG Switch ソフト', 4900, 'クリアしたため出品します。動作確認済み。', '本・音楽・ゲーム', 'テレビゲーム', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6023', '01ARZ3NDEKTSV4RRFFQ69G5FB9', '対戦アクションゲーム PS5 パッケージ版', 5400, 'ディスクに傷なし。初回特典コードは使用済み。', '本・音楽・ゲーム', 'テレビゲーム', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6024', '01ARZ3NDEKTSV4RRFFQ69G5FBA', 'ワイヤレス プロコントローラー 互換品', 2800, 'ジャイロ・連射機能付き。USB-C充電対応。', '本・音楽・ゲーム', 'テレビゲーム', '目立った傷や汚れなし', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6025', '01ARZ3NDEKTSV4RRFFQ69G5FC0', 'ボードゲーム 宝石の煌き 日本語版', 3600, 'カードはスリーブに入れてプレイしていました。', '本・音楽・ゲーム', 'ボードゲーム', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6026', '01ARZ3NDEKTSV4RRFFQ69G5FC1', '協力型カードゲーム ザ・マインド', 1100, '2〜4人用。ルールが簡単で盛り上がります。', '本・音楽・ゲーム', 'ボードゲーム', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6027', '01ARZ3NDEKTSV4RRFFQ69G5FC2', '木製 折りたたみ将棋盤＆駒セット', 3200, '初心者向けの駒の動き解説シート付きです。', '本・音楽・ゲーム', 'ボードゲーム', '目立った傷や汚れなし', 'available'),

    -- 追加: おもちゃ・ホビー (+15件 / 計16件)
    ('01ARZ3NDEKTSV4RRFFQ69G6028', '01ARZ3NDEKTSV4RRFFQ69G5FC3', '1/7スケール アニメキャラクター フィギュア', 9800, 'ガラスケースで飾っていました。外箱あり。', 'おもちゃ・ホビー', 'フィギュア・ぬいぐるみ', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6029', '01ARZ3NDEKTSV4RRFFQ69G5FC4', 'ふわふわ 柴犬 ぬいぐるみ Lサイズ', 2200, 'タグ付き未使用。抱き心地の良いサイズです。', 'おもちゃ・ホビー', 'フィギュア・ぬいぐるみ', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6030', '01ARZ3NDEKTSV4RRFFQ69G5FC5', '可動アクションフィギュア パーツ完備', 4600, '表情パーツ・手首パーツすべて揃っています。', 'おもちゃ・ホビー', 'フィギュア・ぬいぐるみ', '未使用に近い', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6031', '01ARZ3NDEKTSV4RRFFQ69G5FC6', 'トレーディングカード レアカード 5枚まとめ', 3400, '開封後すぐスリーブ保管。プレイ用としてどうぞ。', 'おもちゃ・ホビー', 'トレーディングカード', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6032', '01ARZ3NDEKTSV4RRFFQ69G5FC7', 'カードゲーム用 レザーデッキケース 黒', 1400, 'マグネット開閉式。二重スリーブで100枚収納可。', 'おもちゃ・ホビー', 'トレーディングカード', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6033', '01ARZ3NDEKTSV4RRFFQ69G5FC8', '公式デザイン プレイマット ラバー製', 2600, '筒状に丸めて発送します。目立った汚れなし。', 'おもちゃ・ホビー', 'トレーディングカード', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6034', '01ARZ3NDEKTSV4RRFFQ69G5FC9', '1/144 ロボット プラモデル 未組立', 2900, '積みプラ整理のため出品します。ランナー未開封。', 'おもちゃ・ホビー', 'プラモデル・模型', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6035', '01ARZ3NDEKTSV4RRFFQ69G5FCA', '模型用 薄刃ニッパー＆ヤスリセット', 3100, 'ゲート処理が綺麗にできる精密ニッパーです。', 'おもちゃ・ホビー', 'プラモデル・模型', '目立った傷や汚れなし', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6036', '01ARZ3NDEKTSV4RRFFQ69G5FCB', '1/24 クラシックカー プラモデル キット', 3800, '外箱に少しスレがありますが中身は新品です。', 'おもちゃ・ホビー', 'プラモデル・模型', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6037', '01ARZ3NDEKTSV4RRFFQ69G5FB5', 'ソプラノ ウクレレ マホガニー ケース付', 6800, '初心者にも弾きやすい軽量モデル。チューナー付。', 'おもちゃ・ホビー', '楽器・器材', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6038', '01ARZ3NDEKTSV4RRFFQ69G5FB6', '25鍵盤 USB MIDIキーボード コンパクト', 7500, 'DTM入門に最適。PC接続ケーブル付属します。', 'おもちゃ・ホビー', '楽器・器材', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6039', '01ARZ3NDEKTSV4RRFFQ69G5FB7', 'ギター用 クリップチューナー＆カポタスト', 1500, '液晶が見やすいカラー表示タイプ。電池入り。', 'おもちゃ・ホビー', '楽器・器材', '目立った傷や汚れなし', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6040', '01ARZ3NDEKTSV4RRFFQ69G5FB8', 'アクリルスタンド 限定イベント 3種セット', 2700, '開封済みですが傷もなく美品です。', 'おもちゃ・ホビー', 'キャラクターグッズ', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6041', '01ARZ3NDEKTSV4RRFFQ69G5FB9', '人気アニメ クリアファイル 10枚まとめ売り', 1200, '一番くじやコラボ特典のまとめ売りです。', 'おもちゃ・ホビー', 'キャラクターグッズ', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6042', '01ARZ3NDEKTSV4RRFFQ69G5FBA', '缶バッジ コレクション 6個セット', 1800, 'カバーを付けて保管していました。', 'おもちゃ・ホビー', 'キャラクターグッズ', '目立った傷や汚れなし', 'available'),

    -- 追加: 家電・スマホ・カメラ (+15件 / 計20件)
    ('01ARZ3NDEKTSV4RRFFQ69G6043', '01ARZ3NDEKTSV4RRFFQ69G5FC0', '10.9インチ タブレット Wi-Fi 64GB', 34000, '保護フィルム貼付済み。動画視聴やノート取りに。', '家電・スマホ・カメラ', 'スマホ・タブレット', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6044', '01ARZ3NDEKTSV4RRFFQ69G5FC1', 'SIMフリー スマートフォン 128GB 本体', 28500, 'バッテリー最大容量89%。初期化済みです。', '家電・スマホ・カメラ', 'スマホ・タブレット', 'やや傷や汚れあり', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6045', '01ARZ3NDEKTSV4RRFFQ69G5FC2', 'MagSafe対応 モバイルバッテリー 10000mAh', 4200, 'スタンド付きで充電しながら動画が見られます。', '家電・スマホ・カメラ', 'スマホ・タブレット', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6046', '01ARZ3NDEKTSV4RRFFQ69G5FC3', '27インチ 4K IPS モニター USB-C給電', 29800, 'ドット抜けなし。テレワーク環境におすすめ。', '家電・スマホ・カメラ', 'PC・周辺機器', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6047', '01ARZ3NDEKTSV4RRFFQ69G5FC4', '静音 ワイヤレス トラックボールマウス', 5600, '手首が疲れにくいエルゴノミクス設計です。', '家電・スマホ・カメラ', 'PC・周辺機器', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6048', '01ARZ3NDEKTSV4RRFFQ69G5FC5', '外付け ポータブルSSD 1TB USB3.2', 8900, 'データ移行に数回使用したのみ。フォーマット済み。', '家電・スマホ・カメラ', 'PC・周辺機器', '未使用に近い', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6049', '01ARZ3NDEKTSV4RRFFQ69G5FC6', 'アルミ製 ノートPCスタンド 角度調整可', 2400, '放熱性が高く安定感のあるスタンドです。', '家電・スマホ・カメラ', 'PC・周辺機器', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6050', '01ARZ3NDEKTSV4RRFFQ69G5FC7', '完全ワイヤレスイヤホン ノイキャン搭載', 11200, 'イヤーピース全サイズ付属。アルコール清掃済み。', '家電・スマホ・カメラ', 'オーディオ・イヤホン', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6051', '01ARZ3NDEKTSV4RRFFQ69G5FC8', 'USB コンデンサーマイク ポップガード付', 6400, 'Web会議や配信にクリアな音声を届けられます。', '家電・スマホ・カメラ', 'オーディオ・イヤホン', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6052', '01ARZ3NDEKTSV4RRFFQ69G5FC9', 'コンパクト デジタルカメラ 光学10倍ズーム', 16500, 'ポケットに入るサイズ感。バッテリー2個付き。', '家電・スマホ・カメラ', 'カメラ', 'やや傷や汚れあり', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6053', '01ARZ3NDEKTSV4RRFFQ69G5FCA', '軽量 カーボン三脚 トラベル用 収納袋付', 8200, '旅行に持ち運びやすいコンパクト三脚です。', '家電・スマホ・カメラ', 'カメラ', '目立った傷や汚れなし', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6054', '01ARZ3NDEKTSV4RRFFQ69G5FCB', '電気ケトル 温度調節機能付き 0.8L 黒', 4900, '1℃単位で設定可能。ドリップコーヒーに最適。', '家電・スマホ・カメラ', '生活家電', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6055', '01ARZ3NDEKTSV4RRFFQ69G5FB5', 'コードレス ハンディクリーナー 軽量', 5800, 'デスク周りや車内の掃除に便利です。フィルター予備付。', '家電・スマホ・カメラ', '生活家電', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6056', '01ARZ3NDEKTSV4RRFFQ69G5FB6', '卓上 空気清浄機 静音モード搭載 6畳用', 6700, '寝室やワンルームにぴったりなサイズです。', '家電・スマホ・カメラ', '生活家電', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6057', '01ARZ3NDEKTSV4RRFFQ69G5FB7', 'スチーム 衣類スチーマー ハンディタイプ', 3500, '立ち上がり20秒。朝のシワ伸ばしが時短できます。', '家電・スマホ・カメラ', '生活家電', '目立った傷や汚れなし', 'available'),

    -- 追加: コスメ・美容 (+14件 / 計16件)
    ('01ARZ3NDEKTSV4RRFFQ69G6058', '01ARZ3NDEKTSV4RRFFQ69G5FB8', '高保湿 セラミド化粧水 200ml 未開封', 2200, '敏感肌向け。ストック買いしすぎたため出品します。', 'コスメ・美容', 'スキンケア', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6059', '01ARZ3NDEKTSV4RRFFQ69G5FB9', 'ビタミンC 導入美容液 30ml', 3600, '残量8割ほど。先月開封したばかりです。', 'コスメ・美容', 'スキンケア', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6060', '01ARZ3NDEKTSV4RRFFQ69G5FBA', 'クレンジングバーム 90g スパチュラ付', 2800, '新品未開封。毛穴汚れもすっきり落ちます。', 'コスメ・美容', 'スキンケア', '新品、未使用', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6061', '01ARZ3NDEKTSV4RRFFQ69G5FC0', '4色 アイシャドウパレット ブラウン系', 3900, '2回のみ使用。付属チップは未使用です。', 'コスメ・美容', 'メイクアップ', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6062', '01ARZ3NDEKTSV4RRFFQ69G5FC1', 'ツヤ肌 クッションファンデーション 21号', 2900, '本体＋新品リフィル1個付きのお得セットです。', 'コスメ・美容', 'メイクアップ', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6063', '01ARZ3NDEKTSV4RRFFQ69G5FC2', 'シアー リップティント ローズベージュ', 1450, '試し塗りのみ。イエベ・ブルベ問わず馴染みます。', 'コスメ・美容', 'メイクアップ', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6064', '01ARZ3NDEKTSV4RRFFQ69G5FC3', 'オードパルファム ウッディ＆シトラス 50ml', 7800, 'ユニセックスで使える爽やかな香り。残量9割。', 'コスメ・美容', '香水', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6065', '01ARZ3NDEKTSV4RRFFQ69G5FC4', 'ロールオン パフュームオイル 10ml', 2400, '持ち運びに便利なサイズ。フローラルムスクの香り。', 'コスメ・美容', '香水', '新品、未使用', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6066', '01ARZ3NDEKTSV4RRFFQ69G5FC5', 'ミニ香水 ディスカバリーセット 5本組', 4200, '各2ml。お気に入りの香りを試したい方に。', 'コスメ・美容', '香水', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6067', '01ARZ3NDEKTSV4RRFFQ69G5FC6', 'サロン専売 ダメージケア トリートメント', 3100, '未開封品。しっとりまとまる仕上がりです。', 'コスメ・美容', 'ヘアケア', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6068', '01ARZ3NDEKTSV4RRFFQ69G5FC7', '木製 パドルブラシ 頭皮マッサージ用', 2600, '数回使用後、洗浄・乾燥済みです。', 'コスメ・美容', 'ヘアケア', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6069', '01ARZ3NDEKTSV4RRFFQ69G5FC8', 'マイナスイオン 速乾ヘアドライヤー', 8500, '大風量で乾きが早いです。ノズル付き。', 'コスメ・美容', '美容家電・ツール', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6070', '01ARZ3NDEKTSV4RRFFQ69G5FC9', 'ストレート ヘアアイロン 24mm 耐熱ポーチ付', 4800, '海外対応モデル。温度ロック機能付きです。', 'コスメ・美容', '美容家電・ツール', '未使用に近い', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6071', '01ARZ3NDEKTSV4RRFFQ69G5FCA', 'LEDライト付き 卓上ミラー 三面鏡', 2100, 'USB給電・電池両対応。メイクの細部まで見えます。', 'コスメ・美容', '美容家電・ツール', '目立った傷や汚れなし', 'available'),

    -- 追加: インテリア・日用品 (+13件 / 計20件)
    ('01ARZ3NDEKTSV4RRFFQ69G6072', '01ARZ3NDEKTSV4RRFFQ69G5FCB', 'オーク材 サイドテーブル 丸型 高さ50cm', 6800, 'ソファ横やベッドサイドに丁度いいサイズ。分解発送。', 'インテリア・日用品', '家具・照明', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6073', '01ARZ3NDEKTSV4RRFFQ69G5FB5', '折りたたみ 木製スツール 踏み台兼用', 3200, '来客用の椅子や植物置きにも使えます。', 'インテリア・日用品', '家具・照明', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6074', '01ARZ3NDEKTSV4RRFFQ69G5FB6', 'ペンダントライト ガラスシェード 北欧風', 5500, '引掛シーリング対応。温白色電球付きです。', 'インテリア・日用品', '家具・照明', '未使用に近い', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6075', '01ARZ3NDEKTSV4RRFFQ69G5FB7', 'ホーロー 両手鍋 20cm マットホワイト', 4600, 'IH・ガス両対応。スープや煮込み料理に大活躍。', 'インテリア・日用品', 'キッチン・食器', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6076', '01ARZ3NDEKTSV4RRFFQ69G5FB8', '波佐見焼 マグカップ ペアセット', 2800, '食洗機・電子レンジ対応。未使用の頂き物です。', 'インテリア・日用品', 'キッチン・食器', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6077', '01ARZ3NDEKTSV4RRFFQ69G5FB9', '木製 カッティングボード まな板 オリーブ材', 2500, 'チーズやパンを乗せてそのまま食卓に出せます。', 'インテリア・日用品', 'キッチン・食器', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6078', '01ARZ3NDEKTSV4RRFFQ69G5FBA', '静音 電波掛け時計 ナチュラルウッド', 3600, '秒針のコチコチ音がしない連続秒針タイプです。', 'インテリア・日用品', '雑貨・小物', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6079', '01ARZ3NDEKTSV4RRFFQ69G5FC0', '万年筆 細字F コンバーター＆インク付', 4900, '書き味なめらか。洗浄済みですぐ使えます。', 'インテリア・日用品', '文房具', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6080', '01ARZ3NDEKTSV4RRFFQ69G5FC1', '本革 ペンケース ファスナータイプ キャメル', 2700, '5〜6本スッキリ収まるスリム設計です。', 'インテリア・日用品', '文房具', '未使用に近い', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6081', '01ARZ3NDEKTSV4RRFFQ69G5FC2', '方眼ハードカバーノート A5 2冊セット', 1900, '裏抜けしにくい上質紙。未開封品です。', 'インテリア・日用品', '文房具', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6082', '01ARZ3NDEKTSV4RRFFQ69G5FC3', 'ウール混 ブランケット ひざ掛け チェック柄', 3900, 'デスクワーク時の冷え対策に。クリーニング済み。', 'インテリア・日用品', '寝具・ファブリック', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6083', '01ARZ3NDEKTSV4RRFFQ69G5FC4', '低反発 ネックサポート枕 カバー洗える', 4200, 'カバーは新品に交換済み。高さが合わず出品。', 'インテリア・日用品', '寝具・ファブリック', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6084', '01ARZ3NDEKTSV4RRFFQ69G5FC5', '洗える コットンラグ 130×190cm アイボリー', 5200, 'オールシーズン使える肌触りの良いラグです。', 'インテリア・日用品', '寝具・ファブリック', '目立った傷や汚れなし', 'available'),

    -- 追加: スポーツ・アウトドア (+12件 / 計16件)
    ('01ARZ3NDEKTSV4RRFFQ69G6085', '01ARZ3NDEKTSV4RRFFQ69G5FC6', 'LED ランタン 充電式 暖色・昼白色切替', 3400, 'モバイルバッテリー機能付き。停電対策にも。', 'スポーツ・アウトドア', 'キャンプ・登山', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6086', '01ARZ3NDEKTSV4RRFFQ69G5FC7', '3シーズン用 封筒型シュラフ 寝袋 丸洗い可', 4800, 'キャンプで2回使用。干して収納袋に入れています。', 'スポーツ・アウトドア', 'キャンプ・登山', '目立った傷や汚れなし', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6087', '01ARZ3NDEKTSV4RRFFQ69G5FC8', '可変式 ダンベル 10kg 2個セット', 6500, '床を傷つけにくいラバーコーティング仕様です。', 'スポーツ・アウトドア', 'フィットネス・トレーニング', 'やや傷や汚れあり', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6088', '01ARZ3NDEKTSV4RRFFQ69G5FC9', 'フォームローラー 筋膜リリース用 グレー', 1600, '運動後のストレッチに最適。軽くて頑丈です。', 'スポーツ・アウトドア', 'フィットネス・トレーニング', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6089', '01ARZ3NDEKTSV4RRFFQ69G5FCA', 'トレーニングチューブ 強度別5本セット', 1400, '収納ポーチ・ドアアンカー付属。ほぼ未使用。', 'スポーツ・アウトドア', 'フィットネス・トレーニング', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6090', '01ARZ3NDEKTSV4RRFFQ69G5FCB', 'ランニングシューズ クッションモデル 27.0cm', 6200, '走行距離約30km。ソールの減りはごくわずかです。', 'スポーツ・アウトドア', 'ウェア・シューズ', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6091', '01ARZ3NDEKTSV4RRFFQ69G5FB5', '速乾 ランニング ウィンドブレーカー M', 3500, '背面ベンチレーション＆反射材付きで夜ランに安心。', 'スポーツ・アウトドア', 'ウェア・シューズ', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6092', '01ARZ3NDEKTSV4RRFFQ69G5FB6', 'トレッキングシューズ 防水 25.5cm', 7900, '低山ハイキングで1回のみ着用。洗浄済みです。', 'スポーツ・アウトドア', 'ウェア・シューズ', '未使用に近い', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6093', '01ARZ3NDEKTSV4RRFFQ69G5FB7', '自転車用 USB充電式 高輝度フロントライト', 2400, '最大800ルーメン。防水IPX6対応です。', 'スポーツ・アウトドア', '自転車・パーツ', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6094', '01ARZ3NDEKTSV4RRFFQ69G5FB8', 'ロードバイク用 軽量ヘルメット M/Lサイズ', 5900, '落車歴なし。インナーパッド洗濯済みです。', 'スポーツ・アウトドア', '自転車・パーツ', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6095', '01ARZ3NDEKTSV4RRFFQ69G5FB9', '硬式テニスラケット グリップ2 ケース付', 8800, 'フレームに小傷ありますがヒビはありません。', 'スポーツ・アウトドア', '球技・その他スポーツ', 'やや傷や汚れあり', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6096', '01ARZ3NDEKTSV4RRFFQ69G5FBA', 'バドミントン シャトル 水鳥球 1ダース', 2900, '新品未開封。練習球としておすすめです。', 'スポーツ・アウトドア', '球技・その他スポーツ', '新品、未使用', 'available'),

    -- 追加: 食品・飲料 (+12件 / 計12件 ※すべて未開封)
    ('01ARZ3NDEKTSV4RRFFQ69G6097', '01ARZ3NDEKTSV4RRFFQ69G5FC0', '焼き菓子 フィナンシェ＆マドレーヌ 12個入', 2400, '百貨店購入の未開封ギフト缶。賞味期限余裕あり。', '食品・飲料', '菓子・スイーツ', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6098', '01ARZ3NDEKTSV4RRFFQ69G5FC1', '素焼き ミックスナッツ 無塩 800g 未開封', 1850, 'アーモンド・くるみ・カシューナッツの3種。', '食品・飲料', '菓子・スイーツ', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6099', '01ARZ3NDEKTSV4RRFFQ69G5FC2', 'ベルギー産 ダークチョコレート 詰合せ', 2100, 'カカオ70%。未開封の箱入りです。', '食品・飲料', '菓子・スイーツ', '新品、未使用', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6100', '01ARZ3NDEKTSV4RRFFQ69G5FC3', 'スペシャルティ コーヒー豆 中煎り 400g', 2300, '焙煎後まもない未開封パック。豆のままです。', '食品・飲料', 'コーヒー・お茶・飲料', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6101', '01ARZ3NDEKTSV4RRFFQ69G5FC4', '宇治抹茶＆ほうじ茶 ティーバッグ 2缶セット', 1950, 'お歳暮の頂き物ですが飲みきれないため出品します。', '食品・飲料', 'コーヒー・お茶・飲料', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6102', '01ARZ3NDEKTSV4RRFFQ69G5FC5', 'ドリップバッグコーヒー 飲み比べ 30袋セット', 2600, '3種類のブレンドが楽しめます。個包装未開封。', '食品・飲料', 'コーヒー・お茶・飲料', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6103', '01ARZ3NDEKTSV4RRFFQ69G5FC6', 'エキストラバージン オリーブオイル 500ml', 1900, 'イタリア産コールドプレス。未開封ボトル。', '食品・飲料', '調味料・加工食品', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6104', '01ARZ3NDEKTSV4RRFFQ69G5FC7', '国産 百花はちみつ 300g 非加熱', 2200, 'クセが少なくトーストやヨーグルトに合います。', '食品・飲料', '調味料・加工食品', '新品、未使用', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6105', '01ARZ3NDEKTSV4RRFFQ69G5FC8', '本格スパイスカレー レトルト 6食セット', 2500, 'バターチキン・キーマなど人気3種×2食。未開封。', '食品・飲料', '調味料・加工食品', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6106', '01ARZ3NDEKTSV4RRFFQ69G5FC9', 'ホエイプロテイン チョコレート味 1kg 未開封', 3800, '溶けやすく飲みやすい人気フレーバーです。', '食品・飲料', '健康食品・プロテイン', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6107', '01ARZ3NDEKTSV4RRFFQ69G5FCA', 'プロテインバー 12本入り BOX 未開封', 2200, '間食やトレーニング後のタンパク質補給に。', '食品・飲料', '健康食品・プロテイン', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6108', '01ARZ3NDEKTSV4RRFFQ69G5FCB', 'オーガニック オートミール 1kg×2袋', 1600, 'ロールドオーツ。朝食やお菓子作りに便利です。', '食品・飲料', '健康食品・プロテイン', '新品、未使用', 'available'),

    -- 追加: その他 (+12件 / 計12件)
    ('01ARZ3NDEKTSV4RRFFQ69G6109', '01ARZ3NDEKTSV4RRFFQ69G5FB5', 'ハンドメイド 刺繍入り リネンポーチ', 1650, 'ボタニカル柄の手刺繍ポーチ。コスメ入れに最適。', 'その他', 'ハンドメイド', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6110', '01ARZ3NDEKTSV4RRFFQ69G5FB6', 'ドライフラワー ミニスワッグ 壁掛け用', 2100, 'ユーカリとかすみ草のナチュラルなスワッグです。', 'その他', 'ハンドメイド', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6111', '01ARZ3NDEKTSV4RRFFQ69G5FB7', '本革 ハンドメイド ブックカバー 文庫サイズ', 2400, '手縫いで仕上げたヌメ革のブックカバーです。', 'その他', 'ハンドメイド', '新品、未使用', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6112', '01ARZ3NDEKTSV4RRFFQ69G5FB8', '美術館 企画展 ペア招待券 2枚セット', 2600, '有効期限内に行けなくなったためお譲りします。', 'その他', 'チケット・クーポン', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6113', '01ARZ3NDEKTSV4RRFFQ69G5FB9', '日帰り温泉 施設利用券 2枚組', 1900, '土日祝も利用可能。タオルレンタル付きです。', 'その他', 'チケット・クーポン', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6114', '01ARZ3NDEKTSV4RRFFQ69G5FBA', '映画館 鑑賞券 ムビチケ 1枚', 1400, '全国の対応劇場で利用できます。未使用カード。', 'その他', 'チケット・クーポン', '新品、未使用', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G6115', '01ARZ3NDEKTSV4RRFFQ69G5FC0', '猫用 陶器フードボウル 脚付き 白', 1800, '食べやすい高さ設計。一度洗ったのみの美品。', 'その他', 'ペット用品', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6116', '01ARZ3NDEKTSV4RRFFQ69G5FC1', '小型犬用 ハーネス＆リードセット M', 2300, 'サイズを間違えて購入したため試着のみです。', 'その他', 'ペット用品', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6117', '01ARZ3NDEKTSV4RRFFQ69G5FC2', 'ペット用 折りたたみ キャリーバッグ', 3900, 'メッシュ窓付きで通気性良好。通院やお出かけに。', 'その他', 'ペット用品', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6118', '01ARZ3NDEKTSV4RRFFQ69G5FC3', '機内持ち込み スーツケース 35L シルバー', 7400, 'TSAロック・静音キャスター搭載。2回使用のみ。', 'その他', 'その他', 'やや傷や汚れあり', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6119', '01ARZ3NDEKTSV4RRFFQ69G5FC4', '防災リュック 基本セット 1人用 20点入', 4500, 'ライト・ホイッスル・アルミシート等の基本装備。', 'その他', 'その他', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G6120', '01ARZ3NDEKTSV4RRFFQ69G5FC5', '軽量 折りたたみ傘 晴雨兼用 自動開閉', 2200, 'UVカット99%。バッグに常備しやすいスリム型。', 'その他', 'その他', '未使用に近い', 'available')
ON DUPLICATE KEY UPDATE id = id;

-- ============================================================================
-- 3. ITEM_IMAGES (156件: 複数枚画像あり)
-- ============================================================================
INSERT INTO item_images (id, item_id, image_path, display_order) VALUES
    -- 既存画像
    ('01ARZ3NDEKTSV4RRFFQ69G5FBH', '01ARZ3NDEKTSV4RRFFQ69G5FBB', 'https://images.unsplash.com/photo-1548036328-c9fa89d128fa?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FBI', '01ARZ3NDEKTSV4RRFFQ69G5FBC', 'https://images.unsplash.com/photo-1516035069371-29a1b244cc32?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FBJ', '01ARZ3NDEKTSV4RRFFQ69G5FBD', 'https://images.unsplash.com/photo-1578500494198-246f612d3b3d?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FBK', '01ARZ3NDEKTSV4RRFFQ69G5FBE', 'https://images.unsplash.com/photo-1523275335684-37898b6baf30?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FBL', '01ARZ3NDEKTSV4RRFFQ69G5FBF', 'https://images.unsplash.com/photo-1578749556568-bc2c40e68b61?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FBM', '01ARZ3NDEKTSV4RRFFQ69G5FBG', 'https://images.unsplash.com/photo-1542291026-7eec264c27ff?auto=format&fit=crop&w=900&q=85', 0),

    -- 既存アイテムへの2枚目画像追加 (ギャラリー表示テスト用)
    ('01ARZ3NDEKTSV4RRFFQ69G5FE0', '01ARZ3NDEKTSV4RRFFQ69G5FBB', 'https://images.unsplash.com/photo-1590874103328-eac38a683ce7?auto=format&fit=crop&w=900&q=85', 1),
    ('01ARZ3NDEKTSV4RRFFQ69G5FE1', '01ARZ3NDEKTSV4RRFFQ69G5FBC', 'https://images.unsplash.com/photo-1502920917128-1aa500764cbd?auto=format&fit=crop&w=900&q=85', 1),

    -- 追加アイテムの画像
    ('01ARZ3NDEKTSV4RRFFQ69G5FE2', '01ARZ3NDEKTSV4RRFFQ69G5FD0', 'https://images.unsplash.com/photo-1551537482-f2075a1d41f2?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FE3', '01ARZ3NDEKTSV4RRFFQ69G5FD0', 'https://images.unsplash.com/photo-1576995853123-5a10305d93c0?auto=format&fit=crop&w=900&q=85', 1),
    ('01ARZ3NDEKTSV4RRFFQ69G5FE4', '01ARZ3NDEKTSV4RRFFQ69G5FD1', 'https://images.unsplash.com/photo-1520903920243-00d872a2d1c9?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FE5', '01ARZ3NDEKTSV4RRFFQ69G5FD2', 'https://images.unsplash.com/photo-1627123424574-724758594e93?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FE6', '01ARZ3NDEKTSV4RRFFQ69G5FD3', 'https://images.unsplash.com/photo-1511499767150-a48a237f0083?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FE7', '01ARZ3NDEKTSV4RRFFQ69G5FD4', 'https://images.unsplash.com/photo-1505740420928-5e560c06d30e?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FE8', '01ARZ3NDEKTSV4RRFFQ69G5FD4', 'https://images.unsplash.com/photo-1546435770-a3e426bf472b?auto=format&fit=crop&w=900&q=85', 1),
    ('01ARZ3NDEKTSV4RRFFQ69G5FE9', '01ARZ3NDEKTSV4RRFFQ69G5FD4', 'https://images.unsplash.com/photo-1583394838336-acd977736f90?auto=format&fit=crop&w=900&q=85', 2),
    ('01ARZ3NDEKTSV4RRFFQ69G5FEA', '01ARZ3NDEKTSV4RRFFQ69G5FD5', 'https://images.unsplash.com/photo-1587829741301-dc798b83add3?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FEB', '01ARZ3NDEKTSV4RRFFQ69G5FD6', 'https://images.unsplash.com/photo-1608043152269-423dbba4e7e1?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FEC', '01ARZ3NDEKTSV4RRFFQ69G5FD7', 'https://images.unsplash.com/photo-1617005082133-548c4dd27f35?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FED', '01ARZ3NDEKTSV4RRFFQ69G5FD8', 'https://images.unsplash.com/photo-1507473885765-e6ed057f782c?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FEE', '01ARZ3NDEKTSV4RRFFQ69G5FD9', 'https://images.unsplash.com/photo-1544787219-7f47ccb76574?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FEF', '01ARZ3NDEKTSV4RRFFQ69G5FDA', 'https://images.unsplash.com/photo-1584100936595-c0654b55a2e2?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FEG', '01ARZ3NDEKTSV4RRFFQ69G5FDB', 'https://images.unsplash.com/photo-1602928321679-560bb453f190?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FEH', '01ARZ3NDEKTSV4RRFFQ69G5FDC', 'https://images.unsplash.com/photo-1544716278-ca5e3f4abd8c?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FEJ', '01ARZ3NDEKTSV4RRFFQ69G5FDD', 'https://images.unsplash.com/photo-1539375665275-f9de415ef9ac?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FEK', '01ARZ3NDEKTSV4RRFFQ69G5FDE', 'https://images.unsplash.com/photo-1610890716171-6b1bb98ffd09?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FEM', '01ARZ3NDEKTSV4RRFFQ69G5FDF', 'https://images.unsplash.com/photo-1532012197267-da84d127e765?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FEN', '01ARZ3NDEKTSV4RRFFQ69G5FDG', 'https://images.unsplash.com/photo-1504280390367-361c6d9f38f4?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FEP', '01ARZ3NDEKTSV4RRFFQ69G5FDH', 'https://images.unsplash.com/photo-1592432678016-e910b452f9a2?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FEQ', '01ARZ3NDEKTSV4RRFFQ69G5FDJ', 'https://images.unsplash.com/photo-1523987355523-c7b5b0dd90a7?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FER', '01ARZ3NDEKTSV4RRFFQ69G5FDK', 'https://images.unsplash.com/photo-1602143407151-7111542de6e8?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FES', '01ARZ3NDEKTSV4RRFFQ69G5FDM', 'https://images.unsplash.com/photo-1556228720-195a672e8a03?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FET', '01ARZ3NDEKTSV4RRFFQ69G5FDN', 'https://images.unsplash.com/photo-1608248597279-f99d160bfcbc?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FEV', '01ARZ3NDEKTSV4RRFFQ69G5FDP', 'https://images.unsplash.com/photo-1513364776144-60967b0f800f?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FEW', '01ARZ3NDEKTSV4RRFFQ69G5FDQ', 'https://images.unsplash.com/photo-1614594975525-e45190c55d0b?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G5FEX', '01ARZ3NDEKTSV4RRFFQ69G5FDQ', 'https://images.unsplash.com/photo-1459411552884-841db9b3cc2a?auto=format&fit=crop&w=900&q=85', 1),

    -- サブカテゴリを定義したためさらに追加
    -- ファッション (6001-6013)
    ('01ARZ3NDEKTSV4RRFFQ69G7001', '01ARZ3NDEKTSV4RRFFQ69G6001', 'https://images.unsplash.com/photo-1551537482-f2075a1d41f2?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7002', '01ARZ3NDEKTSV4RRFFQ69G6002', 'https://images.unsplash.com/photo-1576995853123-5a10305d93c0?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7003', '01ARZ3NDEKTSV4RRFFQ69G6003', 'https://images.unsplash.com/photo-1520903920243-00d872a2d1c9?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7004', '01ARZ3NDEKTSV4RRFFQ69G6004', 'https://images.unsplash.com/photo-1551537482-f2075a1d41f2?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7005', '01ARZ3NDEKTSV4RRFFQ69G6005', 'https://images.unsplash.com/photo-1576995853123-5a10305d93c0?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7006', '01ARZ3NDEKTSV4RRFFQ69G6006', 'https://images.unsplash.com/photo-1520903920243-00d872a2d1c9?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7007', '01ARZ3NDEKTSV4RRFFQ69G6007', 'https://images.unsplash.com/photo-1551537482-f2075a1d41f2?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7008', '01ARZ3NDEKTSV4RRFFQ69G6008', 'https://images.unsplash.com/photo-1576995853123-5a10305d93c0?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7009', '01ARZ3NDEKTSV4RRFFQ69G6009', 'https://images.unsplash.com/photo-1576995853123-5a10305d93c0?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7010', '01ARZ3NDEKTSV4RRFFQ69G6010', 'https://images.unsplash.com/photo-1520903920243-00d872a2d1c9?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7011', '01ARZ3NDEKTSV4RRFFQ69G6011', 'https://images.unsplash.com/photo-1542291026-7eec264c27ff?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7012', '01ARZ3NDEKTSV4RRFFQ69G6012', 'https://images.unsplash.com/photo-1548036328-c9fa89d128fa?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7013', '01ARZ3NDEKTSV4RRFFQ69G6013', 'https://images.unsplash.com/photo-1523275335684-37898b6baf30?auto=format&fit=crop&w=900&q=85', 0),

    -- 本・音楽・ゲーム (6014-6027)
    ('01ARZ3NDEKTSV4RRFFQ69G7014', '01ARZ3NDEKTSV4RRFFQ69G6014', 'https://images.unsplash.com/photo-1544716278-ca5e3f4abd8c?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7015', '01ARZ3NDEKTSV4RRFFQ69G6015', 'https://images.unsplash.com/photo-1532012197267-da84d127e765?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7016', '01ARZ3NDEKTSV4RRFFQ69G6016', 'https://images.unsplash.com/photo-1544716278-ca5e3f4abd8c?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7017', '01ARZ3NDEKTSV4RRFFQ69G6017', 'https://images.unsplash.com/photo-1532012197267-da84d127e765?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7018', '01ARZ3NDEKTSV4RRFFQ69G6018', 'https://images.unsplash.com/photo-1544716278-ca5e3f4abd8c?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7019', '01ARZ3NDEKTSV4RRFFQ69G6019', 'https://images.unsplash.com/photo-1539375665275-f9de415ef9ac?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7020', '01ARZ3NDEKTSV4RRFFQ69G6020', 'https://images.unsplash.com/photo-1539375665275-f9de415ef9ac?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7021', '01ARZ3NDEKTSV4RRFFQ69G6021', 'https://images.unsplash.com/photo-1539375665275-f9de415ef9ac?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7022', '01ARZ3NDEKTSV4RRFFQ69G6022', 'https://images.unsplash.com/photo-1610890716171-6b1bb98ffd09?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7023', '01ARZ3NDEKTSV4RRFFQ69G6023', 'https://images.unsplash.com/photo-1610890716171-6b1bb98ffd09?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7024', '01ARZ3NDEKTSV4RRFFQ69G6024', 'https://images.unsplash.com/photo-1587829741301-dc798b83add3?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7025', '01ARZ3NDEKTSV4RRFFQ69G6025', 'https://images.unsplash.com/photo-1610890716171-6b1bb98ffd09?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7026', '01ARZ3NDEKTSV4RRFFQ69G6026', 'https://images.unsplash.com/photo-1610890716171-6b1bb98ffd09?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7027', '01ARZ3NDEKTSV4RRFFQ69G6027', 'https://images.unsplash.com/photo-1610890716171-6b1bb98ffd09?auto=format&fit=crop&w=900&q=85', 0),

    -- おもちゃ・ホビー (6028-6042)
    ('01ARZ3NDEKTSV4RRFFQ69G7028', '01ARZ3NDEKTSV4RRFFQ69G6028', 'https://images.unsplash.com/photo-1513364776144-60967b0f800f?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7029', '01ARZ3NDEKTSV4RRFFQ69G6029', 'https://images.unsplash.com/photo-1584100936595-c0654b55a2e2?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7030', '01ARZ3NDEKTSV4RRFFQ69G6030', 'https://images.unsplash.com/photo-1513364776144-60967b0f800f?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7031', '01ARZ3NDEKTSV4RRFFQ69G6031', 'https://images.unsplash.com/photo-1610890716171-6b1bb98ffd09?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7032', '01ARZ3NDEKTSV4RRFFQ69G6032', 'https://images.unsplash.com/photo-1627123424574-724758594e93?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7033', '01ARZ3NDEKTSV4RRFFQ69G6033', 'https://images.unsplash.com/photo-1610890716171-6b1bb98ffd09?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7034', '01ARZ3NDEKTSV4RRFFQ69G6034', 'https://images.unsplash.com/photo-1513364776144-60967b0f800f?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7035', '01ARZ3NDEKTSV4RRFFQ69G6035', 'https://images.unsplash.com/photo-1513364776144-60967b0f800f?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7036', '01ARZ3NDEKTSV4RRFFQ69G6036', 'https://images.unsplash.com/photo-1513364776144-60967b0f800f?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7037', '01ARZ3NDEKTSV4RRFFQ69G6037', 'https://images.unsplash.com/photo-1539375665275-f9de415ef9ac?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7038', '01ARZ3NDEKTSV4RRFFQ69G6038', 'https://images.unsplash.com/photo-1587829741301-dc798b83add3?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7039', '01ARZ3NDEKTSV4RRFFQ69G6039', 'https://images.unsplash.com/photo-1539375665275-f9de415ef9ac?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7040', '01ARZ3NDEKTSV4RRFFQ69G6040', 'https://images.unsplash.com/photo-1513364776144-60967b0f800f?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7041', '01ARZ3NDEKTSV4RRFFQ69G6041', 'https://images.unsplash.com/photo-1544716278-ca5e3f4abd8c?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7042', '01ARZ3NDEKTSV4RRFFQ69G6042', 'https://images.unsplash.com/photo-1513364776144-60967b0f800f?auto=format&fit=crop&w=900&q=85', 0),

    -- 家電・スマホ・カメラ (6043-6057)
    ('01ARZ3NDEKTSV4RRFFQ69G7043', '01ARZ3NDEKTSV4RRFFQ69G6043', 'https://images.unsplash.com/photo-1587829741301-dc798b83add3?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7044', '01ARZ3NDEKTSV4RRFFQ69G6044', 'https://images.unsplash.com/photo-1523275335684-37898b6baf30?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7045', '01ARZ3NDEKTSV4RRFFQ69G6045', 'https://images.unsplash.com/photo-1608043152269-423dbba4e7e1?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7046', '01ARZ3NDEKTSV4RRFFQ69G6046', 'https://images.unsplash.com/photo-1587829741301-dc798b83add3?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7047', '01ARZ3NDEKTSV4RRFFQ69G6047', 'https://images.unsplash.com/photo-1587829741301-dc798b83add3?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7048', '01ARZ3NDEKTSV4RRFFQ69G6048', 'https://images.unsplash.com/photo-1608043152269-423dbba4e7e1?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7049', '01ARZ3NDEKTSV4RRFFQ69G6049', 'https://images.unsplash.com/photo-1587829741301-dc798b83add3?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7050', '01ARZ3NDEKTSV4RRFFQ69G6050', 'https://images.unsplash.com/photo-1505740420928-5e560c06d30e?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7051', '01ARZ3NDEKTSV4RRFFQ69G6051', 'https://images.unsplash.com/photo-1546435770-a3e426bf472b?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7052', '01ARZ3NDEKTSV4RRFFQ69G6052', 'https://images.unsplash.com/photo-1516035069371-29a1b244cc32?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7053', '01ARZ3NDEKTSV4RRFFQ69G6053', 'https://images.unsplash.com/photo-1502920917128-1aa500764cbd?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7054', '01ARZ3NDEKTSV4RRFFQ69G6054', 'https://images.unsplash.com/photo-1544787219-7f47ccb76574?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7055', '01ARZ3NDEKTSV4RRFFQ69G6055', 'https://images.unsplash.com/photo-1602928321679-560bb453f190?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7056', '01ARZ3NDEKTSV4RRFFQ69G6056', 'https://images.unsplash.com/photo-1602928321679-560bb453f190?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7057', '01ARZ3NDEKTSV4RRFFQ69G6057', 'https://images.unsplash.com/photo-1602928321679-560bb453f190?auto=format&fit=crop&w=900&q=85', 0),

    -- コスメ・美容 (6058-6071)
    ('01ARZ3NDEKTSV4RRFFQ69G7058', '01ARZ3NDEKTSV4RRFFQ69G6058', 'https://images.unsplash.com/photo-1556228720-195a672e8a03?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7059', '01ARZ3NDEKTSV4RRFFQ69G6059', 'https://images.unsplash.com/photo-1608248597279-f99d160bfcbc?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7060', '01ARZ3NDEKTSV4RRFFQ69G6060', 'https://images.unsplash.com/photo-1556228720-195a672e8a03?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7061', '01ARZ3NDEKTSV4RRFFQ69G6061', 'https://images.unsplash.com/photo-1556228720-195a672e8a03?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7062', '01ARZ3NDEKTSV4RRFFQ69G6062', 'https://images.unsplash.com/photo-1608248597279-f99d160bfcbc?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7063', '01ARZ3NDEKTSV4RRFFQ69G6063', 'https://images.unsplash.com/photo-1556228720-195a672e8a03?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7064', '01ARZ3NDEKTSV4RRFFQ69G6064', 'https://images.unsplash.com/photo-1608248597279-f99d160bfcbc?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7065', '01ARZ3NDEKTSV4RRFFQ69G6065', 'https://images.unsplash.com/photo-1556228720-195a672e8a03?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7066', '01ARZ3NDEKTSV4RRFFQ69G6066', 'https://images.unsplash.com/photo-1608248597279-f99d160bfcbc?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7067', '01ARZ3NDEKTSV4RRFFQ69G6067', 'https://images.unsplash.com/photo-1608248597279-f99d160bfcbc?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7068', '01ARZ3NDEKTSV4RRFFQ69G6068', 'https://images.unsplash.com/photo-1556228720-195a672e8a03?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7069', '01ARZ3NDEKTSV4RRFFQ69G6069', 'https://images.unsplash.com/photo-1602928321679-560bb453f190?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7070', '01ARZ3NDEKTSV4RRFFQ69G6070', 'https://images.unsplash.com/photo-1602928321679-560bb453f190?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7071', '01ARZ3NDEKTSV4RRFFQ69G6071', 'https://images.unsplash.com/photo-1507473885765-e6ed057f782c?auto=format&fit=crop&w=900&q=85', 0),

    -- インテリア・日用品 (6072-6084)
    ('01ARZ3NDEKTSV4RRFFQ69G7072', '01ARZ3NDEKTSV4RRFFQ69G6072', 'https://images.unsplash.com/photo-1507473885765-e6ed057f782c?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7073', '01ARZ3NDEKTSV4RRFFQ69G6073', 'https://images.unsplash.com/photo-1578500494198-246f612d3b3d?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7074', '01ARZ3NDEKTSV4RRFFQ69G6074', 'https://images.unsplash.com/photo-1507473885765-e6ed057f782c?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7075', '01ARZ3NDEKTSV4RRFFQ69G6075', 'https://images.unsplash.com/photo-1578749556568-bc2c40e68b61?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7076', '01ARZ3NDEKTSV4RRFFQ69G6076', 'https://images.unsplash.com/photo-1544787219-7f47ccb76574?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7077', '01ARZ3NDEKTSV4RRFFQ69G6077', 'https://images.unsplash.com/photo-1578749556568-bc2c40e68b61?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7078', '01ARZ3NDEKTSV4RRFFQ69G6078', 'https://images.unsplash.com/photo-1578500494198-246f612d3b3d?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7079', '01ARZ3NDEKTSV4RRFFQ69G6079', 'https://images.unsplash.com/photo-1544716278-ca5e3f4abd8c?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7080', '01ARZ3NDEKTSV4RRFFQ69G6080', 'https://images.unsplash.com/photo-1627123424574-724758594e93?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7081', '01ARZ3NDEKTSV4RRFFQ69G6081', 'https://images.unsplash.com/photo-1532012197267-da84d127e765?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7082', '01ARZ3NDEKTSV4RRFFQ69G6082', 'https://images.unsplash.com/photo-1584100936595-c0654b55a2e2?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7083', '01ARZ3NDEKTSV4RRFFQ69G6083', 'https://images.unsplash.com/photo-1584100936595-c0654b55a2e2?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7084', '01ARZ3NDEKTSV4RRFFQ69G6084', 'https://images.unsplash.com/photo-1584100936595-c0654b55a2e2?auto=format&fit=crop&w=900&q=85', 0),

    -- スポーツ・アウトドア (6085-6096)
    ('01ARZ3NDEKTSV4RRFFQ69G7085', '01ARZ3NDEKTSV4RRFFQ69G6085', 'https://images.unsplash.com/photo-1504280390367-361c6d9f38f4?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7086', '01ARZ3NDEKTSV4RRFFQ69G6086', 'https://images.unsplash.com/photo-1523987355523-c7b5b0dd90a7?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7087', '01ARZ3NDEKTSV4RRFFQ69G6087', 'https://images.unsplash.com/photo-1592432678016-e910b452f9a2?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7088', '01ARZ3NDEKTSV4RRFFQ69G6088', 'https://images.unsplash.com/photo-1592432678016-e910b452f9a2?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7089', '01ARZ3NDEKTSV4RRFFQ69G6089', 'https://images.unsplash.com/photo-1592432678016-e910b452f9a2?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7090', '01ARZ3NDEKTSV4RRFFQ69G6090', 'https://images.unsplash.com/photo-1542291026-7eec264c27ff?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7091', '01ARZ3NDEKTSV4RRFFQ69G6091', 'https://images.unsplash.com/photo-1551537482-f2075a1d41f2?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7092', '01ARZ3NDEKTSV4RRFFQ69G6092', 'https://images.unsplash.com/photo-1542291026-7eec264c27ff?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7093', '01ARZ3NDEKTSV4RRFFQ69G6093', 'https://images.unsplash.com/photo-1504280390367-361c6d9f38f4?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7094', '01ARZ3NDEKTSV4RRFFQ69G6094', 'https://images.unsplash.com/photo-1523987355523-c7b5b0dd90a7?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7095', '01ARZ3NDEKTSV4RRFFQ69G6095', 'https://images.unsplash.com/photo-1592432678016-e910b452f9a2?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7096', '01ARZ3NDEKTSV4RRFFQ69G6096', 'https://images.unsplash.com/photo-1592432678016-e910b452f9a2?auto=format&fit=crop&w=900&q=85', 0),

    -- 食品・飲料 (6097-6108)
    ('01ARZ3NDEKTSV4RRFFQ69G7097', '01ARZ3NDEKTSV4RRFFQ69G6097', 'https://images.unsplash.com/photo-1544787219-7f47ccb76574?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7098', '01ARZ3NDEKTSV4RRFFQ69G6098', 'https://images.unsplash.com/photo-1578749556568-bc2c40e68b61?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7099', '01ARZ3NDEKTSV4RRFFQ69G6099', 'https://images.unsplash.com/photo-1544787219-7f47ccb76574?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7100', '01ARZ3NDEKTSV4RRFFQ69G6100', 'https://images.unsplash.com/photo-1544787219-7f47ccb76574?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7101', '01ARZ3NDEKTSV4RRFFQ69G6101', 'https://images.unsplash.com/photo-1544787219-7f47ccb76574?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7102', '01ARZ3NDEKTSV4RRFFQ69G6102', 'https://images.unsplash.com/photo-1544787219-7f47ccb76574?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7103', '01ARZ3NDEKTSV4RRFFQ69G6103', 'https://images.unsplash.com/photo-1602143407151-7111542de6e8?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7104', '01ARZ3NDEKTSV4RRFFQ69G6104', 'https://images.unsplash.com/photo-1578749556568-bc2c40e68b61?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7105', '01ARZ3NDEKTSV4RRFFQ69G6105', 'https://images.unsplash.com/photo-1578749556568-bc2c40e68b61?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7106', '01ARZ3NDEKTSV4RRFFQ69G6106', 'https://images.unsplash.com/photo-1602143407151-7111542de6e8?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7107', '01ARZ3NDEKTSV4RRFFQ69G6107', 'https://images.unsplash.com/photo-1602143407151-7111542de6e8?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7108', '01ARZ3NDEKTSV4RRFFQ69G6108', 'https://images.unsplash.com/photo-1578749556568-bc2c40e68b61?auto=format&fit=crop&w=900&q=85', 0),

    -- その他 (6109-6120)
    ('01ARZ3NDEKTSV4RRFFQ69G7109', '01ARZ3NDEKTSV4RRFFQ69G6109', 'https://images.unsplash.com/photo-1590874103328-eac38a683ce7?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7110', '01ARZ3NDEKTSV4RRFFQ69G6110', 'https://images.unsplash.com/photo-1614594975525-e45190c55d0b?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7111', '01ARZ3NDEKTSV4RRFFQ69G6111', 'https://images.unsplash.com/photo-1627123424574-724758594e93?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7112', '01ARZ3NDEKTSV4RRFFQ69G6112', 'https://images.unsplash.com/photo-1544716278-ca5e3f4abd8c?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7113', '01ARZ3NDEKTSV4RRFFQ69G6113', 'https://images.unsplash.com/photo-1544716278-ca5e3f4abd8c?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7114', '01ARZ3NDEKTSV4RRFFQ69G6114', 'https://images.unsplash.com/photo-1544716278-ca5e3f4abd8c?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7115', '01ARZ3NDEKTSV4RRFFQ69G6115', 'https://images.unsplash.com/photo-1578749556568-bc2c40e68b61?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7116', '01ARZ3NDEKTSV4RRFFQ69G6116', 'https://images.unsplash.com/photo-1548036328-c9fa89d128fa?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7117', '01ARZ3NDEKTSV4RRFFQ69G6117', 'https://images.unsplash.com/photo-1590874103328-eac38a683ce7?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7118', '01ARZ3NDEKTSV4RRFFQ69G6118', 'https://images.unsplash.com/photo-1548036328-c9fa89d128fa?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7119', '01ARZ3NDEKTSV4RRFFQ69G6119', 'https://images.unsplash.com/photo-1504280390367-361c6d9f38f4?auto=format&fit=crop&w=900&q=85', 0),
    ('01ARZ3NDEKTSV4RRFFQ69G7120', '01ARZ3NDEKTSV4RRFFQ69G6120', 'https://images.unsplash.com/photo-1511499767150-a48a237f0083?auto=format&fit=crop&w=900&q=85', 0)
ON DUPLICATE KEY UPDATE id = id;

-- ============================================================================
-- 4. PURCHASES (7件: sold アイテムと完全一致)
-- ============================================================================
INSERT INTO purchases (id, buyer_id, item_id, purchase_price) VALUES
    ('01ARZ3NDEKTSV4RRFFQ69G5FF0', '01ARZ3NDEKTSV4RRFFQ69G5FB7', '01ARZ3NDEKTSV4RRFFQ69G5FD2', 4200),
    ('01ARZ3NDEKTSV4RRFFQ69G5FF1', '01ARZ3NDEKTSV4RRFFQ69G5FB5', '01ARZ3NDEKTSV4RRFFQ69G5FD6', 3600),
    ('01ARZ3NDEKTSV4RRFFQ69G5FF2', '01ARZ3NDEKTSV4RRFFQ69G5FB6', '01ARZ3NDEKTSV4RRFFQ69G5FD9', 3100),
    ('01ARZ3NDEKTSV4RRFFQ69G5FF3', '01ARZ3NDEKTSV4RRFFQ69G5FC0', '01ARZ3NDEKTSV4RRFFQ69G5FDD', 3800),
    ('01ARZ3NDEKTSV4RRFFQ69G5FF4', '01ARZ3NDEKTSV4RRFFQ69G5FC1', '01ARZ3NDEKTSV4RRFFQ69G5FDH', 1800),
    ('01ARZ3NDEKTSV4RRFFQ69G5FF5', '01ARZ3NDEKTSV4RRFFQ69G5FC2', '01ARZ3NDEKTSV4RRFFQ69G5FDN', 1900),
    ('01ARZ3NDEKTSV4RRFFQ69G5FF6', '01ARZ3NDEKTSV4RRFFQ69G5FC8', '01ARZ3NDEKTSV4RRFFQ69G5FDQ', 4100)
ON DUPLICATE KEY UPDATE id = id;

-- ============================================================================
-- 5. CONVERSATIONS (10件)
-- ============================================================================
INSERT INTO conversations (id, item_id, buyer_id, seller_id) VALUES
    -- 購入前問い合わせ
    ('01ARZ3NDEKTSV4RRFFQ69G5FG0', '01ARZ3NDEKTSV4RRFFQ69G5FBB', '01ARZ3NDEKTSV4RRFFQ69G5FB7', '01ARZ3NDEKTSV4RRFFQ69G5FB5'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FG1', '01ARZ3NDEKTSV4RRFFQ69G5FBC', '01ARZ3NDEKTSV4RRFFQ69G5FC0', '01ARZ3NDEKTSV4RRFFQ69G5FB6'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FG2', '01ARZ3NDEKTSV4RRFFQ69G5FD0', '01ARZ3NDEKTSV4RRFFQ69G5FB8', '01ARZ3NDEKTSV4RRFFQ69G5FC0'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FG3', '01ARZ3NDEKTSV4RRFFQ69G5FD4', '01ARZ3NDEKTSV4RRFFQ69G5FC3', '01ARZ3NDEKTSV4RRFFQ69G5FC2'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FG4', '01ARZ3NDEKTSV4RRFFQ69G5FD7', '01ARZ3NDEKTSV4RRFFQ69G5FC5', '01ARZ3NDEKTSV4RRFFQ69G5FC7'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FG5', '01ARZ3NDEKTSV4RRFFQ69G5FDE', '01ARZ3NDEKTSV4RRFFQ69G5FC6', '01ARZ3NDEKTSV4RRFFQ69G5FC0'),
    -- 購入後やり取り
    ('01ARZ3NDEKTSV4RRFFQ69G5FG6', '01ARZ3NDEKTSV4RRFFQ69G5FD2', '01ARZ3NDEKTSV4RRFFQ69G5FB7', '01ARZ3NDEKTSV4RRFFQ69G5FC4'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FG7', '01ARZ3NDEKTSV4RRFFQ69G5FD6', '01ARZ3NDEKTSV4RRFFQ69G5FB5', '01ARZ3NDEKTSV4RRFFQ69G5FC5'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FG8', '01ARZ3NDEKTSV4RRFFQ69G5FD9', '01ARZ3NDEKTSV4RRFFQ69G5FB6', '01ARZ3NDEKTSV4RRFFQ69G5FCA'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FG9', '01ARZ3NDEKTSV4RRFFQ69G5FDQ', '01ARZ3NDEKTSV4RRFFQ69G5FC8', '01ARZ3NDEKTSV4RRFFQ69G5FCA')
ON DUPLICATE KEY UPDATE id = id;

-- ============================================================================
-- 6. MESSAGES (24件)
-- ============================================================================
INSERT INTO messages
    (id, conversation_id, item_id, sender_id, receiver_id, content)
VALUES
    -- レザーショルダーバッグのやり取り
    ('01ARZ3NDEKTSV4RRFFQ69G5FH0', '01ARZ3NDEKTSV4RRFFQ69G5FG0', '01ARZ3NDEKTSV4RRFFQ69G5FBB', '01ARZ3NDEKTSV4RRFFQ69G5FB7', '01ARZ3NDEKTSV4RRFFQ69G5FB5', 'はじめまして。ショルダー紐の長さは調整できますか？'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FH1', '01ARZ3NDEKTSV4RRFFQ69G5FG0', '01ARZ3NDEKTSV4RRFFQ69G5FBB', '01ARZ3NDEKTSV4RRFFQ69G5FB5', '01ARZ3NDEKTSV4RRFFQ69G5FB7', 'コメントありがとうございます！5段階で調整可能です。'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FH2', '01ARZ3NDEKTSV4RRFFQ69G5FG0', '01ARZ3NDEKTSV4RRFFQ69G5FBB', '01ARZ3NDEKTSV4RRFFQ69G5FB7', '01ARZ3NDEKTSV4RRFFQ69G5FB5', 'ありがとうございます。前向きに検討します！'),

    -- フィルムカメラのやり取り
    ('01ARZ3NDEKTSV4RRFFQ69G5FH3', '01ARZ3NDEKTSV4RRFFQ69G5FG1', '01ARZ3NDEKTSV4RRFFQ69G5FBC', '01ARZ3NDEKTSV4RRFFQ69G5FC0', '01ARZ3NDEKTSV4RRFFQ69G5FB6', 'ファインダー内に曇りやカビはありますか？'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FH4', '01ARZ3NDEKTSV4RRFFQ69G5FG1', '01ARZ3NDEKTSV4RRFFQ69G5FBC', '01ARZ3NDEKTSV4RRFFQ69G5FB6', '01ARZ3NDEKTSV4RRFFQ69G5FC0', '目視ではクリアで、撮影に影響する曇りやカビは見当たりません。'),

    -- デニムジャケットのやり取り
    ('01ARZ3NDEKTSV4RRFFQ69G5FH5', '01ARZ3NDEKTSV4RRFFQ69G5FG2', '01ARZ3NDEKTSV4RRFFQ69G5FD0', '01ARZ3NDEKTSV4RRFFQ69G5FB8', '01ARZ3NDEKTSV4RRFFQ69G5FC0', '肩幅と着丈の実寸を教えていただけますか？'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FH6', '01ARZ3NDEKTSV4RRFFQ69G5FG2', '01ARZ3NDEKTSV4RRFFQ69G5FD0', '01ARZ3NDEKTSV4RRFFQ69G5FC0', '01ARZ3NDEKTSV4RRFFQ69G5FB8', '平置きで肩幅45cm、着丈62cmです。'),

    -- ワイヤレスヘッドホンのやり取り
    ('01ARZ3NDEKTSV4RRFFQ69G5FH7', '01ARZ3NDEKTSV4RRFFQ69G5FG3', '01ARZ3NDEKTSV4RRFFQ69G5FD4', '01ARZ3NDEKTSV4RRFFQ69G5FC3', '01ARZ3NDEKTSV4RRFFQ69G5FC2', '13,500円にお値下げは可能でしょうか？即決希望です。'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FH8', '01ARZ3NDEKTSV4RRFFQ69G5FG3', '01ARZ3NDEKTSV4RRFFQ69G5FD4', '01ARZ3NDEKTSV4RRFFQ69G5FC2', '01ARZ3NDEKTSV4RRFFQ69G5FC3', '14,000円まででしたらお値下げ可能です。いかがでしょうか？'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FH9', '01ARZ3NDEKTSV4RRFFQ69G5FG3', '01ARZ3NDEKTSV4RRFFQ69G5FD4', '01ARZ3NDEKTSV4RRFFQ69G5FC3', '01ARZ3NDEKTSV4RRFFQ69G5FC2', '少し検討させてください！お返事ありがとうございます。'),

    -- 単焦点レンズのやり取り
    ('01ARZ3NDEKTSV4RRFFQ69G5FHA', '01ARZ3NDEKTSV4RRFFQ69G5FG4', '01ARZ3NDEKTSV4RRFFQ69G5FD7', '01ARZ3NDEKTSV4RRFFQ69G5FC5', '01ARZ3NDEKTSV4RRFFQ69G5FC7', 'マウントの種類を教えていただけますでしょうか？'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FHB', '01ARZ3NDEKTSV4RRFFQ69G5FG4', '01ARZ3NDEKTSV4RRFFQ69G5FD7', '01ARZ3NDEKTSV4RRFFQ69G5FC7', '01ARZ3NDEKTSV4RRFFQ69G5FC5', 'Eマウント (APS-C対応）になります。'),

    -- ボードゲームのやり取り
    ('01ARZ3NDEKTSV4RRFFQ69G5FHC', '01ARZ3NDEKTSV4RRFFQ69G5FG5', '01ARZ3NDEKTSV4RRFFQ69G5FDE', '01ARZ3NDEKTSV4RRFFQ69G5FC6', '01ARZ3NDEKTSV4RRFFQ69G5FC0', '外箱に破れや凹みはありますか？'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FHD', '01ARZ3NDEKTSV4RRFFQ69G5FG5', '01ARZ3NDEKTSV4RRFFQ69G5FDE', '01ARZ3NDEKTSV4RRFFQ69G5FC0', '01ARZ3NDEKTSV4RRFFQ69G5FC6', '角にわずかなスレがありますが、破れや大きな凹みはありません。'),

    -- 購入後: ミニマルレザー財布
    ('01ARZ3NDEKTSV4RRFFQ69G5FHE', '01ARZ3NDEKTSV4RRFFQ69G5FG6', '01ARZ3NDEKTSV4RRFFQ69G5FD2', '01ARZ3NDEKTSV4RRFFQ69G5FB7', '01ARZ3NDEKTSV4RRFFQ69G5FC4', '購入しました！よろしくお願いいたします。'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FHF', '01ARZ3NDEKTSV4RRFFQ69G5FG6', '01ARZ3NDEKTSV4RRFFQ69G5FD2', '01ARZ3NDEKTSV4RRFFQ69G5FC4', '01ARZ3NDEKTSV4RRFFQ69G5FB7', 'ご購入ありがとうございます。明日中に発送いたします。'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FHG', '01ARZ3NDEKTSV4RRFFQ69G5FG6', '01ARZ3NDEKTSV4RRFFQ69G5FD2', '01ARZ3NDEKTSV4RRFFQ69G5FC4', '01ARZ3NDEKTSV4RRFFQ69G5FB7', '先ほど発送手続きを完了しました。到着まで少々お待ちください。'),

    -- 購入後: 防水スピーカー
    ('01ARZ3NDEKTSV4RRFFQ69G5FHH', '01ARZ3NDEKTSV4RRFFQ69G5FG7', '01ARZ3NDEKTSV4RRFFQ69G5FD6', '01ARZ3NDEKTSV4RRFFQ69G5FB5', '01ARZ3NDEKTSV4RRFFQ69G5FC5', '購入しました。発送をお待ちしております。'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FHJ', '01ARZ3NDEKTSV4RRFFQ69G5FG7', '01ARZ3NDEKTSV4RRFFQ69G5FD6', '01ARZ3NDEKTSV4RRFFQ69G5FC5', '01ARZ3NDEKTSV4RRFFQ69G5FB5', 'ありがとうございます！本日夕方に発送予定です。'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FHK', '01ARZ3NDEKTSV4RRFFQ69G5FG7', '01ARZ3NDEKTSV4RRFFQ69G5FD6', '01ARZ3NDEKTSV4RRFFQ69G5FB5', '01ARZ3NDEKTSV4RRFFQ69G5FC5', '無事に届きました！音も綺麗で大満足です。ありがとうございました。'),

    -- 購入後: コーヒードリッパー
    ('01ARZ3NDEKTSV4RRFFQ69G5FHM', '01ARZ3NDEKTSV4RRFFQ69G5FG8', '01ARZ3NDEKTSV4RRFFQ69G5FD9', '01ARZ3NDEKTSV4RRFFQ69G5FB6', '01ARZ3NDEKTSV4RRFFQ69G5FCA', '購入させていただきました。割れ物なので梱包よろしくお願いします。'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FHN', '01ARZ3NDEKTSV4RRFFQ69G5FG8', '01ARZ3NDEKTSV4RRFFQ69G5FD9', '01ARZ3NDEKTSV4RRFFQ69G5FCA', '01ARZ3NDEKTSV4RRFFQ69G5FB6', '承知いたしました！緩衝材で二重に包んで発送いたします。'),

    -- 購入後: 観葉植物モンステラ
    ('01ARZ3NDEKTSV4RRFFQ69G5FHP', '01ARZ3NDEKTSV4RRFFQ69G5FG9', '01ARZ3NDEKTSV4RRFFQ69G5FDQ', '01ARZ3NDEKTSV4RRFFQ69G5FC8', '01ARZ3NDEKTSV4RRFFQ69G5FCA', '購入しました！受け取りは土日午前中だと助かります。'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FHQ', '01ARZ3NDEKTSV4RRFFQ69G5FG9', '01ARZ3NDEKTSV4RRFFQ69G5FDQ', '01ARZ3NDEKTSV4RRFFQ69G5FCA', '01ARZ3NDEKTSV4RRFFQ69G5FC8', '了解しました。土曜日の午前中指定で手配いたしますね。')
ON DUPLICATE KEY UPDATE id = id;


-- ============================================================================
-- 7. ITEM_COMMENTS (12件: 商品詳細ページの公開コメント)
-- ============================================================================
INSERT INTO item_comments (id, item_id, user_id, content) VALUES
    ('01ARZ3NDEKTSV4RRFFQ69G8001', '01ARZ3NDEKTSV4RRFFQ69G5FBB', '01ARZ3NDEKTSV4RRFFQ69G5FB7', 'こんにちは！A4サイズの書類は入りますでしょうか？'),
    ('01ARZ3NDEKTSV4RRFFQ69G8002', '01ARZ3NDEKTSV4RRFFQ69G5FBB', '01ARZ3NDEKTSV4RRFFQ69G5FB5', 'コメントありがとうございます！A4は少しはみ出しますが、長財布や500mlペットボトルは余裕で入ります。'),
    ('01ARZ3NDEKTSV4RRFFQ69G8003', '01ARZ3NDEKTSV4RRFFQ69G5FBB', '01ARZ3NDEKTSV4RRFFQ69G5FB8', '素敵ですね！前向きに検討させていただきます。'),
    ('01ARZ3NDEKTSV4RRFFQ69G8004', '01ARZ3NDEKTSV4RRFFQ69G5FBC', '01ARZ3NDEKTSV4RRFFQ69G5FC0', '電池は付属していますか？'),
    ('01ARZ3NDEKTSV4RRFFQ69G8005', '01ARZ3NDEKTSV4RRFFQ69G5FBC', '01ARZ3NDEKTSV4RRFFQ69G5FB6', 'テスト用の電池を入れた状態でお送りしますのですぐ撮影できます！'),
    ('01ARZ3NDEKTSV4RRFFQ69G8006', '01ARZ3NDEKTSV4RRFFQ69G5FD4', '01ARZ3NDEKTSV4RRFFQ69G5FC3', 'イヤーパッドの劣化具合はどの程度でしょうか？'),
    ('01ARZ3NDEKTSV4RRFFQ69G8007', '01ARZ3NDEKTSV4RRFFQ69G5FD4', '01ARZ3NDEKTSV4RRFFQ69G5FC2', 'ひび割れや剥がれはなく、クッションもしっかり残っています。'),
    ('01ARZ3NDEKTSV4RRFFQ69G8008', '01ARZ3NDEKTSV4RRFFQ69G5FDM', '01ARZ3NDEKTSV4RRFFQ69G5FB5', '使用期限はいつ頃まででしょうか？'),
    ('01ARZ3NDEKTSV4RRFFQ69G8009', '01ARZ3NDEKTSV4RRFFQ69G5FDM', '01ARZ3NDEKTSV4RRFFQ69G5FC1', '来年の秋頃までたっぷり余裕があります！ぜひご検討ください。'),
    ('01ARZ3NDEKTSV4RRFFQ69G8010', '01ARZ3NDEKTSV4RRFFQ69G5FD0', '01ARZ3NDEKTSV4RRFFQ69G5FB9', '身長168cmだと少しゆったりめでしょうか？'),
    ('01ARZ3NDEKTSV4RRFFQ69G8011', '01ARZ3NDEKTSV4RRFFQ69G5FD0', '01ARZ3NDEKTSV4RRFFQ69G5FC0', 'ちょうど程よくゆとりを持って着られるサイズ感だと思います！'),
    ('01ARZ3NDEKTSV4RRFFQ69G8012', '01ARZ3NDEKTSV4RRFFQ69G5FBF', '01ARZ3NDEKTSV4RRFFQ69G5FCA', '食洗機には対応していますか？')
ON DUPLICATE KEY UPDATE id = id;

-- ============================================================================
-- 8. USER_FOLLOWS (18件: 出品者フォロー関係)
-- ============================================================================
INSERT INTO user_follows (follower_id, followee_id) VALUES
    ('01ARZ3NDEKTSV4RRFFQ69G5FB6', '01ARZ3NDEKTSV4RRFFQ69G5FB5'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB7', '01ARZ3NDEKTSV4RRFFQ69G5FB5'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB8', '01ARZ3NDEKTSV4RRFFQ69G5FB5'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC0', '01ARZ3NDEKTSV4RRFFQ69G5FB5'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB5', '01ARZ3NDEKTSV4RRFFQ69G5FB6'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB7', '01ARZ3NDEKTSV4RRFFQ69G5FB6'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC1', '01ARZ3NDEKTSV4RRFFQ69G5FB6'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB5', '01ARZ3NDEKTSV4RRFFQ69G5FB7'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB9', '01ARZ3NDEKTSV4RRFFQ69G5FB7'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB5', '01ARZ3NDEKTSV4RRFFQ69G5FC1'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB8', '01ARZ3NDEKTSV4RRFFQ69G5FC1'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC4', '01ARZ3NDEKTSV4RRFFQ69G5FC1'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB6', '01ARZ3NDEKTSV4RRFFQ69G5FC0'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC2', '01ARZ3NDEKTSV4RRFFQ69G5FC0'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC3', '01ARZ3NDEKTSV4RRFFQ69G5FC2'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC5', '01ARZ3NDEKTSV4RRFFQ69G5FC2'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB7', '01ARZ3NDEKTSV4RRFFQ69G5FC3'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC6', '01ARZ3NDEKTSV4RRFFQ69G5FCA')
ON DUPLICATE KEY UPDATE follower_id = follower_id;


-- ============================================================================
-- 7. ITEM_COMMENTS (12件: 商品詳細ページの公開コメント)
-- ============================================================================
INSERT INTO item_comments (id, item_id, user_id, content) VALUES
    ('01ARZ3NDEKTSV4RRFFQ69G8001', '01ARZ3NDEKTSV4RRFFQ69G5FBB', '01ARZ3NDEKTSV4RRFFQ69G5FB7', 'こんにちは！A4サイズの書類は入りますでしょうか？'),
    ('01ARZ3NDEKTSV4RRFFQ69G8002', '01ARZ3NDEKTSV4RRFFQ69G5FBB', '01ARZ3NDEKTSV4RRFFQ69G5FB5', 'コメントありがとうございます！A4は少しはみ出しますが、長財布や500mlペットボトルは余裕で入ります。'),
    ('01ARZ3NDEKTSV4RRFFQ69G8003', '01ARZ3NDEKTSV4RRFFQ69G5FBB', '01ARZ3NDEKTSV4RRFFQ69G5FB8', '素敵ですね！前向きに検討させていただきます。'),
    ('01ARZ3NDEKTSV4RRFFQ69G8004', '01ARZ3NDEKTSV4RRFFQ69G5FBC', '01ARZ3NDEKTSV4RRFFQ69G5FC0', '電池は付属していますか？'),
    ('01ARZ3NDEKTSV4RRFFQ69G8005', '01ARZ3NDEKTSV4RRFFQ69G5FBC', '01ARZ3NDEKTSV4RRFFQ69G5FB6', 'テスト用の電池を入れた状態でお送りしますのですぐ撮影できます！'),
    ('01ARZ3NDEKTSV4RRFFQ69G8006', '01ARZ3NDEKTSV4RRFFQ69G5FD4', '01ARZ3NDEKTSV4RRFFQ69G5FC3', 'イヤーパッドの劣化具合はどの程度でしょうか？'),
    ('01ARZ3NDEKTSV4RRFFQ69G8007', '01ARZ3NDEKTSV4RRFFQ69G5FD4', '01ARZ3NDEKTSV4RRFFQ69G5FC2', 'ひび割れや剥がれはなく、クッションもしっかり残っています。'),
    ('01ARZ3NDEKTSV4RRFFQ69G8008', '01ARZ3NDEKTSV4RRFFQ69G5FDM', '01ARZ3NDEKTSV4RRFFQ69G5FB5', '使用期限はいつ頃まででしょうか？'),
    ('01ARZ3NDEKTSV4RRFFQ69G8009', '01ARZ3NDEKTSV4RRFFQ69G5FDM', '01ARZ3NDEKTSV4RRFFQ69G5FC1', '来年の秋頃までたっぷり余裕があります！ぜひご検討ください。'),
    ('01ARZ3NDEKTSV4RRFFQ69G8010', '01ARZ3NDEKTSV4RRFFQ69G5FD0', '01ARZ3NDEKTSV4RRFFQ69G5FB9', '身長168cmだと少しゆったりめでしょうか？'),
    ('01ARZ3NDEKTSV4RRFFQ69G8011', '01ARZ3NDEKTSV4RRFFQ69G5FD0', '01ARZ3NDEKTSV4RRFFQ69G5FC0', 'ちょうど程よくゆとりを持って着られるサイズ感だと思います！'),
    ('01ARZ3NDEKTSV4RRFFQ69G8012', '01ARZ3NDEKTSV4RRFFQ69G5FBF', '01ARZ3NDEKTSV4RRFFQ69G5FCA', '食洗機には対応していますか？')
ON DUPLICATE KEY UPDATE id = id;

-- ============================================================================
-- 8. USER_FOLLOWS (18件: 出品者フォロー関係)
-- ============================================================================
INSERT INTO user_follows (follower_id, followee_id) VALUES
    ('01ARZ3NDEKTSV4RRFFQ69G5FB6', '01ARZ3NDEKTSV4RRFFQ69G5FB5'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB7', '01ARZ3NDEKTSV4RRFFQ69G5FB5'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB8', '01ARZ3NDEKTSV4RRFFQ69G5FB5'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC0', '01ARZ3NDEKTSV4RRFFQ69G5FB5'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB5', '01ARZ3NDEKTSV4RRFFQ69G5FB6'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB7', '01ARZ3NDEKTSV4RRFFQ69G5FB6'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC1', '01ARZ3NDEKTSV4RRFFQ69G5FB6'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB5', '01ARZ3NDEKTSV4RRFFQ69G5FB7'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB9', '01ARZ3NDEKTSV4RRFFQ69G5FB7'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB5', '01ARZ3NDEKTSV4RRFFQ69G5FC1'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB8', '01ARZ3NDEKTSV4RRFFQ69G5FC1'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC4', '01ARZ3NDEKTSV4RRFFQ69G5FC1'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB6', '01ARZ3NDEKTSV4RRFFQ69G5FC0'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC2', '01ARZ3NDEKTSV4RRFFQ69G5FC0'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC3', '01ARZ3NDEKTSV4RRFFQ69G5FC2'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC5', '01ARZ3NDEKTSV4RRFFQ69G5FC2'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB7', '01ARZ3NDEKTSV4RRFFQ69G5FC3'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC6', '01ARZ3NDEKTSV4RRFFQ69G5FCA')
ON DUPLICATE KEY UPDATE follower_id = follower_id;
