FROM node:24-alpine
WORKDIR /app
ENV NODE_ENV=production HOST=0.0.0.0 PORT=3737 BANCO=/app/dados/vale.db
COPY package*.json ./
RUN npm ci --omit=dev
COPY src ./src
COPY web ./web
COPY LICENSE NOTICE ./
RUN mkdir -p dados && chown node:node dados
USER node
VOLUME /app/dados
EXPOSE 3737
HEALTHCHECK CMD wget -qO- http://127.0.0.1:3737/api/estado || exit 1
CMD ["node", "src/servidor.ts"]
