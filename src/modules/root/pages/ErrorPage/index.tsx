import { useLocation } from 'react-router';
import * as locales from 'modules/root/locales';

/** Takes the place of a page that threw while rendering. */
export default function ErrorPage() {
  const { pathname, search } = useLocation();

  return (
    <>
      <h1>{locales.PAGE_BROKE}</h1>
      <p>
        <a href={`${pathname}${search}`}>{locales.RELOAD_PAGE}</a>
      </p>
    </>
  );
}
