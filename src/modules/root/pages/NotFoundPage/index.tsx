import { Link } from 'react-router';
import * as locales from 'modules/root/locales';
import { SitePath } from 'modules/root/paths';

export default function NotFoundPage() {
  return (
    <>
      <h1>{locales.PAGE_NOT_FOUND}</h1>
      <p>
        <Link to={SitePath.Queue}>{locales.BACK_TO_QUEUE}</Link>
      </p>
    </>
  );
}
