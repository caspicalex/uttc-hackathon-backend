-- ============================================================================
-- 1. USERS (18件)
-- password: <username>password
-- ============================================================================
INSERT INTO users (id, username, email, password_hash) VALUES
    -- 既存ユーザー
    ('01ARZ3NDEKTSV4RRFFQ69G5FB5', 'mii',         'mii@example.test',    '$2a$10$iRwAgDkPJKW0L4UUrXkEPOQDMnjz1j6md7UtnUDbf7Dbft.7K2EqO'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB6', 'haru',        'haru@example.test',   '$2a$10$ZdVOF6bO/d50m6r9nYdX4e5.5xF9.J1ELLxoCBvn2fDRSyb9h66Ie'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB7', 'ao',          'ao@example.test',     '$2a$10$0y6Y7nhoq1lTEdgOMAoASuYvQ.XIFMoBj.9jqYHWFCKEC1ksO/iOK'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB8', 'yuki',        'yuki@example.test',   '$2a$10$a0.lAtqBE3MQb25yoRHZhOLDwRrEKRKqPVm6oxewdhn1hctxowdZ6'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FB9', 'nana',        'nana@example.test',   '$2a$10$TIgC5Al8vj0wZD9UMolpMebY50MB8nKIE3Ry.VMkBOhBiwIaGGRo6'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FBA', 'kei',         'kei@example.test',    '$2a$10$KPM6Gto1yVbhCYudFJOhF.G8CFIdx9Cvx13horM26fwxnDPsJ5R0O'),
    -- 追加ユーザー
    ('01ARZ3NDEKTSV4RRFFQ69G5FC0', 'ren',         'ren@example.test',    '$2a$10$9AimnVQnmJDBcvITwSLqF.chXaHOC00H.wx0bQypIVOPa7M0/Z7PO'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC1', 'hana',        'hana@example.test',   '$2a$10$.s6ELys8ZHJy3tHtU.DMUO0epijiViCywG3afKpWScgScmzu0uRKa'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC2', 'sora',        'sora@example.test',   '$2a$10$DHeodU24A90B6Nf1matdc.MqpFhLyfnPuqp7XunbXU0bY47Std0q6'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC3', 'riku',        'riku@example.test',   '$2a$10$FQvTfdVkL61DAxZGoRlDK.LR5kybeOpnkmz4r2b.BiJ8JFdca69W2'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC4', 'yua',         'yua@example.test',    '$2a$10$LZN.kiBCmrDr78Hqn1TMyu50/JSLEM9zyyHQZrEVM66SBTkaMVq8y'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC5', 'kaito',       'kaito@example.test',  '$2a$10$ba/6MyXeLoRE7/TXZ8Y76.76HwgCRNXjS0RieF0U882phUdmTQZvq'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC6', 'mio',         'mio@example.test',    '$2a$10$WurYxnfqDn2ET9leEe5fIefFE89LzylGuK6w5EnGnGyr1UXu.Zm0i'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC7', 'taku',        'taku@example.test',   '$2a$10$v8b/HroxzgtBtwrNI1mix.hhWUh/eX.1HCJmcSmvo1iEoH28.pSGe'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC8', 'rin',         'rin@example.test',    '$2a$10$v1C0IcXbytOHWZn5gRoVBO1Y3MittMc6TnkneWniOI1r8gLPp5b/C'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FC9', 'daiki',       'daiki@example.test',  '$2a$10$8zQfiVU3LujBa7ghgF9INuuzqamxvo/eJcSPkr3fi.sDO3iIy.uK.'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FCA', 'sakura',      'sakura@example.test', '$2a$10$aKoQE39ujQpKRMS.HL7Gq.v91jy/uAF4catQALbRXyBVgh1fYMLdS'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FCB', 'sho',         'sho@example.test',    '$2a$10$wm.6vbb6J/hdN.0V8vyKvue5CRXf2CU4fNKP6S1sn9TTlSso5nlA6')
ON DUPLICATE KEY UPDATE id = id;

-- ============================================================================
-- 2. PRODUCTS (32件: available 23件 / sold 7件)
-- ============================================================================
INSERT INTO items
    (id, seller_id, title, price, details, category, quality, sold_status)
VALUES
    -- 既存アイテム
    ('01ARZ3NDEKTSV4RRFFQ69G5FBB', '01ARZ3NDEKTSV4RRFFQ69G5FB5', 'レザーショルダーバッグ', 4800, 'やわらかな本革のショルダーバッグ。使用感少なめです。', 'ファッション', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FBC', '01ARZ3NDEKTSV4RRFFQ69G5FB6', 'フィルムカメラ OLYMPUS', 7600, '動作確認済み。レトロな写真が撮れます。', '家電・スマホ・カメラ', 'やや傷や汚れあり', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FBD', '01ARZ3NDEKTSV4RRFFQ69G5FB7', 'ハンドメイド フラワーベース', 2200, '一点ものの小さな花瓶。デスクにもぴったり。', 'インテリア・日用品', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FBE', '01ARZ3NDEKTSV4RRFFQ69G5FB8', '北欧デザインの腕時計', 5900, 'シンプルで合わせやすいデザインです。電池交換済み。', 'ファッション', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FBF', '01ARZ3NDEKTSV4RRFFQ69G5FB9', '暮らしのうつわ 2枚セット', 3400, '作家さんの器です。食卓が明るくなります。', 'インテリア・日用品', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FBG', '01ARZ3NDEKTSV4RRFFQ69G5FBA', 'キャンバススニーカー', 2800, '春色のスニーカー。数回着用しました。', 'ファッション', 'やや傷や汚れあり', 'available'),

    -- 追加アイテム (ファッション)
    ('01ARZ3NDEKTSV4RRFFQ69G5FD0', '01ARZ3NDEKTSV4RRFFQ69G5FC0', 'ヴィンテージ デニムジャケット Mサイズ', 6500, '程よい色落ちが魅力のデニムジャケット。春・秋に活躍します。', 'ファッション', 'やや傷や汚れあり', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FD1', '01ARZ3NDEKTSV4RRFFQ69G5FC1', 'カシミヤ100% ストール ベージュ', 8900, '肌触りの良いカシミヤストールです。クリーニング済み。', 'ファッション', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FD2', '01ARZ3NDEKTSV4RRFFQ69G5FC4', 'ミニマル レザー財布 二つ折り', 4200, 'コンパクトでポケットに収まりやすい本革財布です。', 'ファッション', '目立った傷や汚れなし', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FD3', '01ARZ3NDEKTSV4RRFFQ69G5FC6', 'UVカット サングラス べっ甲柄', 1980, '試着のみの美品です。専用ケースをお付けします。', 'ファッション', '新品、未使用', 'available'),

    -- 追加アイテム (家電・スマホ・カメラ)
    ('01ARZ3NDEKTSV4RRFFQ69G5FD4', '01ARZ3NDEKTSV4RRFFQ69G5FC2', 'ノイズキャンセリング ワイヤレスヘッドホン', 14800, '音質良好、バッテリー持ちも問題ありません。充電ケーブル付属。', '家電・スマホ・カメラ', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FD5', '01ARZ3NDEKTSV4RRFFQ69G5FC3', 'メカニカルキーボード 茶軸 テンキーレス', 9200, '打鍵感が心地よい茶軸モデル。キーキャップ洗浄済みです。', '家電・スマホ・カメラ', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FD6', '01ARZ3NDEKTSV4RRFFQ69G5FC5', 'Bluetooth ポータブルスピーカー 防水', 3600, 'アウトドアやお風呂でも使える防水スピーカーです。', '家電・スマホ・カメラ', 'やや傷や汚れあり', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FD7', '01ARZ3NDEKTSV4RRFFQ69G5FC7', 'ミラーレス一眼用 単焦点レンズ 35mm', 21500, '明るいボケ感が楽しめます。レンズフード・キャップ付き。', '家電・スマホ・カメラ', '未使用に近い', 'available'),

    -- 追加アイテム (インテリア・日用品)
    ('01ARZ3NDEKTSV4RRFFQ69G5FD8', '01ARZ3NDEKTSV4RRFFQ69G5FC8', '真鍮のデスクランプ LED電球付き', 7400, '温かみのある光で読書灯に最適です。高さ調整可能。', 'インテリア・日用品', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FD9', '01ARZ3NDEKTSV4RRFFQ69G5FCA', 'コーヒードリッパー＆サーバーセット', 3100, '耐熱ガラス製。ハンドドリップを始めたい方におすすめです。', 'インテリア・日用品', '未使用に近い', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDA', '01ARZ3NDEKTSV4RRFFQ69G5FB7', 'リネン クッションカバー 2枚組', 2400, 'ナチュラルな風合いの生成りリネン。45×45cm対応。', 'インテリア・日用品', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDB', '01ARZ3NDEKTSV4RRFFQ69G5FB9', 'アロマディフューザー 超音波式', 2900, '間接照明としても使える木目調デザイン。動作確認済み。', 'インテリア・日用品', '目立った傷や汚れなし', 'available'),

    -- 追加アイテム (本・音楽・ゲーム)
    ('01ARZ3NDEKTSV4RRFFQ69G5FDC', '01ARZ3NDEKTSV4RRFFQ69G5FC9', 'Webデザイン基礎教本 改訂版', 1500, '書き込みなし。カバーにわずかなスレがあります。', '本・音楽・ゲーム', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDD', '01ARZ3NDEKTSV4RRFFQ69G5FCB', 'アナログレコード ジャズ名盤 LP', 3800, '盤面良好、音飛びなし。ジャケットも綺麗な状態です。', '本・音楽・ゲーム', '目立った傷や汚れなし', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDE', '01ARZ3NDEKTSV4RRFFQ69G5FC0', 'ボードゲーム カタン スタンダード版', 2700, 'パーツ欠品なし。友人との集まりで数回遊びました。', '本・音楽・ゲーム', '目立った傷や汚れなし', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDF', '01ARZ3NDEKTSV4RRFFQ69G5FC3', 'アルゴリズム図鑑＆設計入門 2冊セット', 2600, 'エンジニア初学者におすすめの2冊セットです。', '本・音楽・ゲーム', '未使用に近い', 'available'),

    -- 追加アイテム (スポーツ・レジャー)
    ('01ARZ3NDEKTSV4RRFFQ69G5FDG', '01ARZ3NDEKTSV4RRFFQ69G5FC5', 'ソロキャンプ用 アルミクッカーセット', 3300, '軽量でスタッキング可能。収納メッシュ袋付きです。', 'スポーツ・レジャー', 'やや傷や汚れあり', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDH', '01ARZ3NDEKTSV4RRFFQ69G5FC7', 'ヨガマット 6mm ストラップ付き', 1800, '滑りにくいTPE素材。アルコール消毒済みです。', 'スポーツ・レジャー', '目立った傷や汚れなし', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDJ', '01ARZ3NDEKTSV4RRFFQ69G5FC9', '折りたたみ アウトドアチェア 軽量', 4500, '耐荷重120kg。キャンプやフェスに便利です。', 'スポーツ・レジャー', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDK', '01ARZ3NDEKTSV4RRFFQ69G5FCB', 'ステンレス 真空断熱ボトル 500ml', 2100, '保温・保冷力抜群。未使用品ですが箱はありません。', 'スポーツ・レジャー', '新品、未使用', 'available'),

    -- 追加アイテム (コスメ・美容 / ホビー・グッズ)
    ('01ARZ3NDEKTSV4RRFFQ69G5FDM', '01ARZ3NDEKTSV4RRFFQ69G5FC1', 'オーガニック ハンドクリーム 3本セット', 2500, 'ラベンダー・シトラス・ローズの香り。ギフトにも。', 'コスメ・美容', '新品、未使用', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDN', '01ARZ3NDEKTSV4RRFFQ69G5FC4', 'ボタニカル ヘアオイル 100ml', 1900, '残量9割以上。香りが合わなかったため出品します。', 'コスメ・美容', '未使用に近い', 'sold'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDP', '01ARZ3NDEKTSV4RRFFQ69G5FC6', '水彩絵の具 24色セット 筆付き', 2300, '数色のみ試し塗りしました。ほぼ新品状態です。', 'ホビー・グッズ', '未使用に近い', 'available'),
    ('01ARZ3NDEKTSV4RRFFQ69G5FDQ', '01ARZ3NDEKTSV4RRFFQ69G5FCA', '観葉植物 モンステラ 陶器鉢付き', 4100, '元気に育っています。丁寧に梱包して発送します。', 'インテリア・日用品', '目立った傷や汚れなし', 'sold')
ON DUPLICATE KEY UPDATE id = id;

-- ============================================================================
-- 3. ITEM_IMAGES (40件: 複数枚画像あり)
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
    ('01ARZ3NDEKTSV4RRFFQ69G5FEX', '01ARZ3NDEKTSV4RRFFQ69G5FDQ', 'https://images.unsplash.com/photo-1459411552884-841db9b3cc2a?auto=format&fit=crop&w=900&q=85', 1)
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
