import { NavLink, Outlet, ScrollRestoration } from 'react-router';
import { CONTENT_ID, NAVIGATION_ITEMS } from 'modules/root/constants';
import * as locales from 'modules/root/locales';
import styles from './styles.module.css';

/** What every page has around it. */
export default function Shell() {
  return (
    <>
      <a className={styles.skip} href={`#${CONTENT_ID}`}>
        {locales.SKIP_TO_CONTENT}
      </a>
      <header className={styles.header}>
        <p className={styles.name}>{locales.APP_NAME}</p>
        <nav className={styles.navigation} aria-label={locales.MAIN_NAVIGATION}>
          {NAVIGATION_ITEMS.map(({ label, path }) => (
            <NavLink key={path} className={styles.link} to={path} end>
              {label}
            </NavLink>
          ))}
        </nav>
      </header>
      <main className={styles.content} id={CONTENT_ID} tabIndex={-1}>
        <Outlet />
      </main>
      <ScrollRestoration />
    </>
  );
}
