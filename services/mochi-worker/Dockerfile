FROM docker.io/oven/bun:1.1
WORKDIR /app
COPY package.json tsconfig.json ./
RUN bun install
COPY src ./src
CMD ["bun", "run", "start"]
