# 軽量な公式Nginxイメージを使用
FROM nginx:alpine

# 💡 修正: デフォルトのconfファイルを削除して競合を防ぐ
RUN rm /etc/nginx/conf.d/default.conf

# 設定ファイルと静的ファイルをコンテナ内にコピー
COPY nginx.conf /etc/nginx/nginx.conf 

# html: index.html などの静的コンテンツ
COPY html /usr/share/nginx/html

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]