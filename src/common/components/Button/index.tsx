import styles from './styles.module.css';
import type { ButtonProps } from './types';

export default function Button({
  variant = 'outline',
  className = '',
  type = 'button',
  ...props
}: ButtonProps) {
  return (
    <button
      {...props}
      type={type}
      className={`${styles.button} ${styles[variant]} ${className}`}
    />
  );
}
