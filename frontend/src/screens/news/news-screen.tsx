import { useState } from 'react';
import { FollowPage } from './follow-page';
import { NewsPage } from './news-page';

export function NewsScreen() {
  const [follows, setFollows] = useState(false);
  return follows ? <FollowPage onBack={() => setFollows(false)} /> : <NewsPage onFollow={() => setFollows(true)} />;
}
