import { Globe } from 'lucide-react';
import { useConfirm } from '../../components/confirm-dialog';
import { useToast } from '../../components/toast';
import { messageOf } from '../../lib/call';
import { t } from '../../lib/translate';
import { useNewsStore } from './news-context';

/** Follows a website, and asks about every other one it leads to. Answers whether it is followed now. */
export function useFollow() {
  const store = useNewsStore();
  const confirm = useConfirm();
  const toast = useToast();
  const goOn = async (address: string, subdomains: boolean, also: string[]): Promise<boolean> => {
    try {
      const { ask, site } = await store.follow(address, subdomains, also);
      if (ask) return await allow(address, subdomains, also, ask);
      toast(t(site?.by_links ? 'news.followed_later' : 'news.followed', { name: site?.name ?? address }));
      return true;
    } catch (error) {
      toast(messageOf(error), 'err');
      return false;
    }
  };
  const allow = async (address: string, subdomains: boolean, also: string[], ask: string) => {
    const yes = await confirm({ title: t('news.ask_title'), text: t('news.ask_text', { address }), thing: { icon: Globe, title: ask, detail: t('news.ask_detail') }, confirmLabel: t('news.ask_yes') });
    return yes ? goOn(address, subdomains, [...also, ask]) : false;
  };
  return { follow: (address: string, subdomains = false) => goOn(address, subdomains, []), allow };
}
