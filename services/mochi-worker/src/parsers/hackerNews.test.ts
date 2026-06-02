import { describe, expect, test } from "bun:test";
import { parseHackerNewsFrontPage } from "./hackerNews";

describe("parseHackerNewsFrontPage", () => {
  test("extracts front-page stories from Hacker News table rows", () => {
    const html = `
      <tr class='athing submission' id='4321'>
        <td><span class='rank'>1.</span></td>
        <td class='title'><span class='titleline'><a href='https://example.com/story'>A useful story</a></span></td>
      </tr>
      <tr>
        <td></td>
        <td class='subtext'>
          <span class='score' id='score_4321'>123 points</span>
          by <a class='hnuser' href='user?id=alice'>alice</a>
          <span class='age'><a href='item?id=4321'>2 hours ago</a></span>
          | <a href='hide?id=4321'>hide</a>
          | <a href='item?id=4321'>45 comments</a>
        </td>
      </tr>
      <tr class='spacer'></tr>
      <tr class='athing submission' id='4322'>
        <td><span class='rank'>2.</span></td>
        <td class='title'><span class='titleline'><a href='item?id=4322'>Ask HN: Something</a></span></td>
      </tr>
      <tr>
        <td></td>
        <td class='subtext'>
          <span class='score' id='score_4322'>5 points</span>
          by <a class='hnuser' href='user?id=bob'>bob</a>
          <span class='age'><a href='item?id=4322'>10 minutes ago</a></span>
          | <a href='item?id=4322'>discuss</a>
        </td>
      </tr>
    `;

    const result = parseHackerNewsFrontPage({ url: "https://news.ycombinator.com", html });

    expect(result.source).toBe("hacker-news");
    expect(result.stories).toHaveLength(2);
    expect(result.stories[0]).toEqual({
      hnId: "4321",
      rank: 1,
      title: "A useful story",
      url: "https://example.com/story",
      points: 123,
      author: "alice",
      comments: 45,
    });
    expect(result.stories[1]).toEqual({
      hnId: "4322",
      rank: 2,
      title: "Ask HN: Something",
      url: "https://news.ycombinator.com/item?id=4322",
      points: 5,
      author: "bob",
      comments: 0,
    });
  });
});
